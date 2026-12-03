package service_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// acciones devuelve las acciones registradas sobre un recurso, en orden
func acciones(t *testing.T, a service.AlmacenAuditoria, recurso string, id uuid.UUID) []string {
	t.Helper()
	registros, err := a.ListarAuditoria(context.Background(), recurso, id)
	if err != nil {
		t.Fatal(err)
	}
	lista := []string{}
	for _, r := range registros {
		lista = append(lista, r.Accion)
	}
	return lista
}

func esperarAcciones(t *testing.T, a service.AlmacenAuditoria, recurso string, id uuid.UUID, esperadas ...string) {
	t.Helper()
	if got := acciones(t, a, recurso, id); strings.Join(got, ",") != strings.Join(esperadas, ",") {
		t.Fatalf("auditoría de %s %s: se esperaba %v, llegó %v", recurso, id, esperadas, got)
	}
}

// Cada cambio de usuarios, roles, asignaciones y perfiles deja quién, qué y cuándo
func TestAuditoriaRegistraCadaCambio(t *testing.T) {
	e := nuevoEntorno(t)
	admin := como(memoria.IDUsuarioAdmin, service.PermisoUsuariosAdministrar, service.PermisoRolesAdministrar,
		service.PermisoPerfilesOperar)

	// Usuarios y asignaciones
	u, err := e.usuarios.Crear(admin, service.NuevoUsuario{Correo: "Ana@Ejemplo.cl", Contrasena: "una-clave-segura"})
	if err != nil {
		t.Fatal(err)
	}
	bloqueado := service.EstadoBloqueado
	if _, err := e.usuarios.Actualizar(admin, u.ID, service.CambiosUsuario{Estado: &bloqueado}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.usuarios.AsignarRoles(admin, u.ID, []uuid.UUID{memoria.IDRolOperador}); err != nil {
		t.Fatal(err)
	}
	if err := e.usuarios.Desactivar(admin, u.ID); err != nil {
		t.Fatal(err)
	}
	esperarAcciones(t, e.almacen, service.RecursoUsuario, u.ID,
		service.AccionCrear, service.AccionActualizar, service.AccionAsignarRoles, service.AccionDesactivar)

	// Roles
	r, err := e.roles.Crear(admin, service.NuevoRol{Nombre: "recepcionista", Permisos: []string{"reservas:operar"}})
	if err != nil {
		t.Fatal(err)
	}
	descripcion := "Atiende el mesón"
	if _, err := e.roles.Actualizar(admin, r.ID, service.CambiosRol{Descripcion: &descripcion}); err != nil {
		t.Fatal(err)
	}
	if err := e.roles.Eliminar(admin, r.ID); err != nil {
		t.Fatal(err)
	}
	esperarAcciones(t, e.almacen, service.RecursoRol, r.ID,
		service.AccionCrear, service.AccionActualizar, service.AccionEliminar)

	// Perfil y contraseña, hechos por el propio usuario
	propio := como(memoria.IDUsuarioUsuario)
	if _, err := e.perfiles.Guardar(propio, service.Perfil{UsuarioID: memoria.IDUsuarioUsuario, Nombre: "Ulises", Apellido: "Pérez"}); err != nil {
		t.Fatal(err)
	}
	if err := e.sesiones.CambiarContrasena(propio, "usuario-dev-local", "otra-clave-larga"); err != nil {
		t.Fatal(err)
	}
	esperarAcciones(t, e.almacen, service.RecursoPerfil, memoria.IDUsuarioUsuario, service.AccionGuardar)
	esperarAcciones(t, e.almacen, service.RecursoUsuario, memoria.IDUsuarioUsuario, service.AccionCambiarContrasena)

	// Quién y qué cambió
	registros, _ := e.almacen.ListarAuditoria(context.Background(), service.RecursoUsuario, u.ID)
	for _, reg := range registros {
		if reg.ActorID != memoria.IDUsuarioAdmin || reg.OcurridoEn.IsZero() {
			t.Fatalf("%s: falta el actor o la fecha: %+v", reg.Accion, reg)
		}
	}
	cambio, _ := json.Marshal(registros[1].Detalle)
	if string(cambio) != `{"estado":{"antes":"activo","despues":"bloqueado"}}` {
		t.Fatalf("detalle de la actualización: %s", cambio)
	}
	propios, _ := e.almacen.ListarAuditoria(context.Background(), service.RecursoUsuario, memoria.IDUsuarioUsuario)
	if propios[0].ActorID != memoria.IDUsuarioUsuario {
		t.Fatalf("el cambio de contraseña debía quedar a nombre del propio usuario: %v", propios[0].ActorID)
	}
}

// Un cambio que se rechaza no deja registro
func TestAuditoriaNoRegistraCambiosRechazados(t *testing.T) {
	e := nuevoEntorno(t)
	admin := como(memoria.IDUsuarioAdmin, service.PermisoUsuariosAdministrar, service.PermisoRolesAdministrar)

	esperar(t, e.usuarios.Desactivar(admin, memoria.IDUsuarioAdmin), service.ErrConflicto)
	esperar(t, e.roles.Eliminar(admin, memoria.IDRolUsuario), service.ErrConflicto)
	_, err := e.usuarios.Crear(admin, service.NuevoUsuario{Correo: "admin@dev.local", Contrasena: "una-clave-segura"})
	esperar(t, err, service.ErrConflicto)

	esperarAcciones(t, e.almacen, service.RecursoUsuario, memoria.IDUsuarioAdmin)
	esperarAcciones(t, e.almacen, service.RecursoRol, memoria.IDRolUsuario)
}

// La auditoría nunca guarda contraseñas ni hashes
func TestAuditoriaSinSecretos(t *testing.T) {
	e := nuevoEntorno(t)
	admin := como(memoria.IDUsuarioAdmin, service.PermisoUsuariosAdministrar)
	u, err := e.usuarios.Crear(admin, service.NuevoUsuario{Correo: "ana@ejemplo.cl", Contrasena: "clave-muy-secreta"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.sesiones.CambiarContrasena(como(u.ID), "clave-muy-secreta", "otra-clave-secreta"); err != nil {
		t.Fatal(err)
	}
	registros, _ := e.almacen.ListarAuditoria(context.Background(), service.RecursoUsuario, u.ID)
	todo, _ := json.Marshal(registros)
	for _, secreto := range []string{"clave-muy-secreta", "otra-clave-secreta", "$2a$", "hash"} {
		if strings.Contains(string(todo), secreto) {
			t.Fatalf("la auditoría contiene %q: %s", secreto, todo)
		}
	}
}
