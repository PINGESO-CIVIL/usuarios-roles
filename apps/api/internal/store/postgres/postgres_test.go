package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// Estas pruebas necesitan un PostgreSQL vacío en TEST_DATABASE_URL
// Sin esa variable se saltan, en el pipeline la entrega un servicio de PostgreSQL

var ahora = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// nuevoStore deja la base con el esquema de las migraciones y sin datos
func nuevoStore(t *testing.T) *Postgres {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no está definida")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	for _, sql := range migracionesUp(t) {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	return Nuevo(pool)
}

// migracionesUp lee la parte Up de cada migración de goose, en orden
func migracionesUp(t *testing.T) []string {
	t.Helper()
	archivos, err := filepath.Glob(filepath.Join("..", "..", "..", "db", "migrations", "*.sql"))
	if err != nil || len(archivos) == 0 {
		t.Fatalf("no se encontraron migraciones: %v", err)
	}
	sort.Strings(archivos)
	var partes []string
	for _, archivo := range archivos {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		texto := string(contenido)
		inicio := strings.Index(texto, "-- +goose Up")
		fin := strings.Index(texto, "-- +goose Down")
		if inicio < 0 || fin < inicio {
			t.Fatalf("%s no tiene las secciones Up y Down", archivo)
		}
		partes = append(partes, texto[inicio:fin])
	}
	return partes
}

func usuarioDePrueba(correo string, rolIDs ...uuid.UUID) service.Usuario {
	if rolIDs == nil {
		rolIDs = []uuid.UUID{}
	}
	return service.Usuario{
		ID: uuid.New(), Correo: correo, HashContrasena: []byte("hash"), Estado: service.EstadoActivo,
		RolIDs: rolIDs, CreadoEn: ahora, ActualizadoEn: ahora,
	}
}

func rolDePrueba(nombre string, permisos ...string) service.Rol {
	if permisos == nil {
		permisos = []string{}
	}
	return service.Rol{ID: uuid.New(), Nombre: nombre, Permisos: permisos, CreadoEn: ahora, ActualizadoEn: ahora}
}

func sinError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func esperarError(t *testing.T, err, esperado error) {
	t.Helper()
	if !errors.Is(err, esperado) {
		t.Fatalf("se esperaba %v, llegó %v", esperado, err)
	}
}

func TestUsuarios(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	rol := rolDePrueba("recepcionista", "reservas:operar")
	sinError(t, s.CrearRol(ctx, rol))

	ana := usuarioDePrueba("ana@ejemplo.cl", rol.ID)
	sinError(t, s.CrearUsuario(ctx, ana))
	beto := usuarioDePrueba("beto@ejemplo.cl")
	beto.CreadoEn = ahora.Add(time.Minute)
	beto.Estado = service.EstadoBloqueado
	sinError(t, s.CrearUsuario(ctx, beto))

	t.Run("correo repetido sin distinguir mayúsculas", func(t *testing.T) {
		esperarError(t, s.CrearUsuario(ctx, usuarioDePrueba("ANA@ejemplo.cl")), service.ErrConflicto)
	})

	t.Run("obtener y buscar por correo", func(t *testing.T) {
		u, err := s.ObtenerUsuario(ctx, ana.ID)
		sinError(t, err)
		if u.Correo != ana.Correo || string(u.HashContrasena) != "hash" || len(u.RolIDs) != 1 || u.RolIDs[0] != rol.ID {
			t.Fatalf("usuario leído distinto al guardado: %+v", u)
		}
		u, err = s.BuscarUsuarioPorCorreo(ctx, "Ana@Ejemplo.CL")
		sinError(t, err)
		if u.ID != ana.ID {
			t.Fatal("la búsqueda por correo debía encontrar a Ana")
		}
		_, err = s.ObtenerUsuario(ctx, uuid.New())
		esperarError(t, err, service.ErrNoEncontrado)
		_, err = s.BuscarUsuarioPorCorreo(ctx, "nadie@ejemplo.cl")
		esperarError(t, err, service.ErrNoEncontrado)
	})

	t.Run("listar con filtros y páginas", func(t *testing.T) {
		lista, total, err := s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 1, Limite: 10})
		sinError(t, err)
		if total != 2 || len(lista) != 2 || lista[0].ID != ana.ID || len(lista[0].RolIDs) != 1 {
			t.Fatalf("listado inesperado: total %d, %+v", total, lista)
		}
		lista, total, err = s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 2, Limite: 1})
		sinError(t, err)
		if total != 2 || len(lista) != 1 || lista[0].ID != beto.ID || lista[0].RolIDs == nil {
			t.Fatalf("la segunda página debía traer a Beto: %+v", lista)
		}
		lista, total, err = s.ListarUsuarios(ctx, service.FiltroUsuarios{
			Pagina: 1, Limite: 10, Estado: service.EstadoBloqueado, Correo: "BETO",
		})
		sinError(t, err)
		if total != 1 || lista[0].ID != beto.ID {
			t.Fatalf("el filtro debía dejar solo a Beto: %+v", lista)
		}
	})

	t.Run("actualizar reemplaza datos y roles, sin tocar contraseña ni último acceso", func(t *testing.T) {
		despues := beto
		despues.Correo = "roberto@ejemplo.cl"
		despues.Estado = service.EstadoInactivo
		despues.RolIDs = []uuid.UUID{rol.ID}
		despues.UltimoAcceso = &ahora
		despues.HashContrasena = []byte("otro-hash")
		sinError(t, s.ActualizarUsuario(ctx, despues))
		u, err := s.ObtenerUsuario(ctx, beto.ID)
		sinError(t, err)
		if u.Correo != "roberto@ejemplo.cl" || u.Estado != service.EstadoInactivo || len(u.RolIDs) != 1 {
			t.Fatalf("actualización incompleta: %+v", u)
		}
		if u.UltimoAcceso != nil || string(u.HashContrasena) != string(beto.HashContrasena) {
			t.Fatalf("la contraseña y el último acceso no debían cambiar: %+v", u)
		}

		despues.RolIDs = nil
		sinError(t, s.ActualizarUsuario(ctx, despues))
		u, err = s.ObtenerUsuario(ctx, beto.ID)
		sinError(t, err)
		if len(u.RolIDs) != 0 {
			t.Fatalf("debía quedar sin roles: %+v", u.RolIDs)
		}

		despues.Correo = "ana@ejemplo.cl"
		esperarError(t, s.ActualizarUsuario(ctx, despues), service.ErrConflicto)
		esperarError(t, s.ActualizarUsuario(ctx, usuarioDePrueba("fantasma@ejemplo.cl")), service.ErrNoEncontrado)
	})

	t.Run("contar usuarios con un rol", func(t *testing.T) {
		todos, err := s.ContarUsuariosConRol(ctx, rol.ID)
		sinError(t, err)
		activos, err := s.ContarUsuariosActivosConRol(ctx, rol.ID)
		sinError(t, err)
		if todos != 1 || activos != 1 {
			t.Fatalf("se esperaba 1 y 1, llegó %d y %d", todos, activos)
		}
	})
}

func TestRoles(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	zeta := rolDePrueba("zeta", "b:operar", "a:operar")
	alfa := rolDePrueba("alfa")
	sinError(t, s.CrearRol(ctx, zeta))
	sinError(t, s.CrearRol(ctx, alfa))
	esperarError(t, s.CrearRol(ctx, rolDePrueba("alfa")), service.ErrConflicto)

	roles, err := s.ListarRoles(ctx)
	sinError(t, err)
	if len(roles) != 2 || roles[0].Nombre != "alfa" || len(roles[0].Permisos) != 0 || roles[1].Permisos[0] != "a:operar" {
		t.Fatalf("los roles debían venir por nombre y con sus permisos ordenados: %+v", roles)
	}

	r, err := s.BuscarRolPorNombre(ctx, "zeta")
	sinError(t, err)
	if r.ID != zeta.ID || len(r.Permisos) != 2 {
		t.Fatalf("rol inesperado: %+v", r)
	}
	_, err = s.BuscarRolPorNombre(ctx, "nadie")
	esperarError(t, err, service.ErrNoEncontrado)

	zeta.Descripcion = "Otra"
	zeta.Permisos = []string{"c:administrar"}
	sinError(t, s.ActualizarRol(ctx, zeta))
	r, err = s.ObtenerRol(ctx, zeta.ID)
	sinError(t, err)
	if r.Descripcion != "Otra" || len(r.Permisos) != 1 || r.Permisos[0] != "c:administrar" {
		t.Fatalf("actualización incompleta: %+v", r)
	}
	esperarError(t, s.ActualizarRol(ctx, rolDePrueba("fantasma")), service.ErrNoEncontrado)

	// Un rol asignado no se puede borrar
	sinError(t, s.CrearUsuario(ctx, usuarioDePrueba("ana@ejemplo.cl", zeta.ID)))
	esperarError(t, s.EliminarRol(ctx, zeta.ID), service.ErrConflicto)

	sinError(t, s.EliminarRol(ctx, alfa.ID))
	_, err = s.ObtenerRol(ctx, alfa.ID)
	esperarError(t, err, service.ErrNoEncontrado)
	esperarError(t, s.EliminarRol(ctx, alfa.ID), service.ErrNoEncontrado)
}

func TestPerfiles(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	ana := usuarioDePrueba("ana@ejemplo.cl")
	sinError(t, s.CrearUsuario(ctx, ana))

	_, err := s.ObtenerPerfil(ctx, ana.ID)
	esperarError(t, err, service.ErrNoEncontrado)

	telefono := "+56911111111"
	sinError(t, s.GuardarPerfil(ctx, service.Perfil{
		UsuarioID: ana.ID, Nombre: "Ana", Apellido: "Pérez", Telefono: &telefono,
		Atributos: map[string]any{"rut": "1-9"}, ActualizadoEn: ahora,
	}))
	sinError(t, s.GuardarPerfil(ctx, service.Perfil{
		UsuarioID: ana.ID, Nombre: "Ana", Apellido: "Soto", ActualizadoEn: ahora,
	}))
	p, err := s.ObtenerPerfil(ctx, ana.ID)
	sinError(t, err)
	if p.Apellido != "Soto" || p.Telefono != nil || len(p.Atributos) != 0 {
		t.Fatalf("el perfil debía quedar reemplazado: %+v", p)
	}

	// Un perfil de un usuario que no existe choca con la referencia a usuarios
	esperarError(t, s.GuardarPerfil(ctx, service.Perfil{
		UsuarioID: uuid.New(), Nombre: "X", Apellido: "Y", ActualizadoEn: ahora,
	}), service.ErrConflicto)
}

// Dos registros simultáneos con el mismo correo, solo uno queda guardado
func TestRegistrosSimultaneosConElMismoCorreo(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	const intentos = 10
	var wg sync.WaitGroup
	errores := make([]error, intentos)
	for i := range intentos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			correo := "ana@ejemplo.cl"
			if i%2 == 1 {
				correo = "ANA@ejemplo.cl"
			}
			errores[i] = s.CrearUsuario(ctx, usuarioDePrueba(correo))
		}()
	}
	wg.Wait()
	exitos, conflictos := 0, 0
	for _, err := range errores {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, service.ErrConflicto):
			conflictos++
		default:
			t.Fatalf("error inesperado: %v", err)
		}
	}
	if exitos != 1 || conflictos != intentos-1 {
		t.Fatalf("se esperaba 1 éxito y %d conflictos, llegó %d y %d", intentos-1, exitos, conflictos)
	}
}

func TestSeedSeCargaUnaSolaVez(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, memoria.CargarSeed(ctx, s, bcrypt.MinCost))
	sinError(t, memoria.CargarSeed(ctx, s, bcrypt.MinCost))

	_, total, err := s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 1, Limite: 10})
	sinError(t, err)
	if total != len(memoria.UsuariosSeed) {
		t.Fatalf("se esperaban %d usuarios seed, hay %d", len(memoria.UsuariosSeed), total)
	}
	admin, err := s.BuscarUsuarioPorCorreo(ctx, "admin@dev.local")
	sinError(t, err)
	if bcrypt.CompareHashAndPassword(admin.HashContrasena, []byte("admin-dev-local")) != nil {
		t.Fatal("la contraseña del administrador seed no coincide")
	}
	if _, err := s.ObtenerPerfil(ctx, admin.ID); err != nil {
		t.Fatalf("el administrador seed debía tener perfil: %v", err)
	}
}

// Dos administradores se desactivan al mismo tiempo, uno de los dos tiene que fallar
func TestNuncaQuedanCeroAdministradores(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, memoria.CargarSeed(ctx, s, bcrypt.MinCost))
	usuarios := service.NuevoUsuarios(s, s, bcrypt.MinCost, func() time.Time { return ahora })

	for intento := range 20 {
		// Deja dos administradores activos: el del seed y el operador
		_, err := usuarios.AsignarRoles(ctx, memoria.IDUsuarioOperador, []uuid.UUID{memoria.IDRolAdministrador})
		sinError(t, err)
		activo := service.EstadoActivo
		for _, id := range []uuid.UUID{memoria.IDUsuarioAdmin, memoria.IDUsuarioOperador} {
			_, err := usuarios.Actualizar(ctx, id, service.CambiosUsuario{Estado: &activo})
			sinError(t, err)
		}

		var wg sync.WaitGroup
		errores := make([]error, 2)
		for i, id := range []uuid.UUID{memoria.IDUsuarioAdmin, memoria.IDUsuarioOperador} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errores[i] = usuarios.Desactivar(ctx, id)
			}()
		}
		wg.Wait()

		activos, err := s.ContarUsuariosActivosConRol(ctx, memoria.IDRolAdministrador)
		sinError(t, err)
		if activos != 1 {
			t.Fatalf("intento %d: quedaron %d administradores activos (errores: %v)", intento, activos, errores)
		}
		fallidos := 0
		for _, err := range errores {
			if err != nil {
				esperarError(t, err, service.ErrConflicto)
				fallidos++
			}
		}
		if fallidos != 1 {
			t.Fatalf("intento %d: se esperaba que fallara uno, fallaron %d", intento, fallidos)
		}
	}
}

// El login solo cambia el último acceso, no toca los roles ni la fecha de actualización
func TestRegistrarAccesoSoloCambiaElUltimoAcceso(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	rol := rolDePrueba("recepcionista", "reservas:operar")
	sinError(t, s.CrearRol(ctx, rol))
	u := usuarioDePrueba("ana@ejemplo.cl", rol.ID)
	sinError(t, s.CrearUsuario(ctx, u))

	cuando := ahora.Add(time.Hour)
	sinError(t, s.RegistrarAcceso(ctx, u.ID, cuando))

	guardado, err := s.ObtenerUsuario(ctx, u.ID)
	sinError(t, err)
	if guardado.UltimoAcceso == nil || !guardado.UltimoAcceso.Equal(cuando) {
		t.Fatalf("último acceso: se esperaba %v, llegó %v", cuando, guardado.UltimoAcceso)
	}
	if !guardado.ActualizadoEn.Equal(u.ActualizadoEn) {
		t.Fatalf("la fecha de actualización no debía cambiar: %v", guardado.ActualizadoEn)
	}
	if len(guardado.RolIDs) != 1 || guardado.RolIDs[0] != rol.ID {
		t.Fatalf("los roles no debían cambiar: %v", guardado.RolIDs)
	}
	esperarError(t, s.RegistrarAcceso(ctx, uuid.New(), cuando), service.ErrNoEncontrado)
}

// Si nunca hubo administradores activos, la regla no impide editar a los demás usuarios
func TestSinAdministradoresPreviosSePuedeEditar(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, s.CrearRol(ctx, rolDePrueba(service.RolAdministrador, "usuarios:administrar")))
	u := usuarioDePrueba("ana@ejemplo.cl")
	sinError(t, s.CrearUsuario(ctx, u))
	u.Estado = service.EstadoBloqueado
	sinError(t, s.ActualizarUsuario(ctx, u))
}
