package postgres

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

func accionesEnBase(t *testing.T, s *Postgres, recurso string, id uuid.UUID) []string {
	t.Helper()
	registros, err := s.ListarAuditoria(context.Background(), recurso, id)
	sinError(t, err)
	lista := []string{}
	for _, r := range registros {
		lista = append(lista, r.Accion)
	}
	return lista
}

// Los cambios quedan en la tabla auditoria, con actor, fecha y detalle
func TestAuditoriaEnPostgres(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, memoria.CargarSeed(ctx, s, bcrypt.MinCost))
	reloj := func() time.Time { return ahora }
	usuarios := service.NuevoUsuarios(s, s, bcrypt.MinCost, reloj)
	roles := service.NuevoRoles(s, s, reloj)
	perfiles := service.NuevoPerfiles(s, s, reloj)
	admin := service.ConSesion(ctx, service.Sesion{
		UsuarioID: memoria.IDUsuarioAdmin, Permisos: []string{service.PermisoPerfilesOperar},
	})

	u, err := usuarios.Crear(admin, service.NuevoUsuario{Correo: "ana@ejemplo.cl", Contrasena: "una-clave-segura"})
	sinError(t, err)
	_, err = usuarios.AsignarRoles(admin, u.ID, []uuid.UUID{memoria.IDRolOperador})
	sinError(t, err)
	sinError(t, usuarios.Desactivar(admin, u.ID))
	r, err := roles.Crear(admin, service.NuevoRol{Nombre: "recepcionista", Permisos: []string{"reservas:operar"}})
	sinError(t, err)
	sinError(t, roles.Eliminar(admin, r.ID))
	_, err = perfiles.Guardar(admin, service.Perfil{UsuarioID: u.ID, Nombre: "Ana", Apellido: "Pérez"})
	sinError(t, err)

	esperarLista(t, accionesEnBase(t, s, service.RecursoUsuario, u.ID),
		service.AccionCrear, service.AccionAsignarRoles, service.AccionDesactivar)
	esperarLista(t, accionesEnBase(t, s, service.RecursoRol, r.ID), service.AccionCrear, service.AccionEliminar)
	esperarLista(t, accionesEnBase(t, s, service.RecursoPerfil, u.ID), service.AccionGuardar)

	registros, err := s.ListarAuditoria(ctx, service.RecursoUsuario, u.ID)
	sinError(t, err)
	for _, reg := range registros {
		if reg.ActorID != memoria.IDUsuarioAdmin || reg.OcurridoEn.IsZero() {
			t.Fatalf("%s: falta el actor o la fecha: %+v", reg.Accion, reg)
		}
	}
	detalle, _ := json.Marshal(registros[1].Detalle)
	esperado := `{"antes":[],"despues":["` + memoria.IDRolOperador.String() + `"]}`
	if string(detalle) != esperado {
		t.Fatalf("detalle de la asignación: se esperaba %s, llegó %s", esperado, detalle)
	}

	// El seed no viene de una sesión y no deja registros
	esperarLista(t, accionesEnBase(t, s, service.RecursoUsuario, memoria.IDUsuarioAdmin))
}

// El registro va en la misma transacción que el cambio: si uno falla, no queda ninguno
func TestAuditoriaEnLaMismaTransaccion(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, memoria.CargarSeed(ctx, s, bcrypt.MinCost))
	usuarios := service.NuevoUsuarios(s, s, bcrypt.MinCost, func() time.Time { return ahora })
	admin := service.ConSesion(ctx, service.Sesion{UsuarioID: memoria.IDUsuarioAdmin})

	// El cambio se rechaza: el último administrador no se desactiva, y no queda registro
	esperarError(t, usuarios.Desactivar(admin, memoria.IDUsuarioAdmin), service.ErrConflicto)
	esperarLista(t, accionesEnBase(t, s, service.RecursoUsuario, memoria.IDUsuarioAdmin))

	// El registro se rechaza (jsonb no acepta el carácter nulo): el cambio se deshace
	u := usuarioDePrueba("beto@ejemplo.cl")
	conEventoMalo := service.ConEvento(ctx, service.AccionCrear, service.RecursoUsuario, u.ID,
		map[string]any{"nota": "con \x00 nulo"})
	esperarError(t, s.CrearUsuario(conEventoMalo, u), service.ErrDatoInvalido)
	_, err := s.ObtenerUsuario(ctx, u.ID)
	esperarError(t, err, service.ErrNoEncontrado)
}

func esperarLista(t *testing.T, llego []string, esperado ...string) {
	t.Helper()
	if len(llego) != len(esperado) {
		t.Fatalf("se esperaba %v, llegó %v", esperado, llego)
	}
	for i := range esperado {
		if llego[i] != esperado[i] {
			t.Fatalf("se esperaba %v, llegó %v", esperado, llego)
		}
	}
}
