package postgres

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// Traducción de los errores de PostgreSQL (N2), filtro literal, seed en una transacción y
// la carrera entre un cambio del administrador y un cambio de contraseña

// esperarNegocio revisa la causa y el mensaje que verá el cliente
func esperarNegocio(t *testing.T, err, causa error, mensaje string) {
	t.Helper()
	esperarError(t, err, causa)
	var negocio *service.ErrorNegocio
	if !errors.As(err, &negocio) || negocio.Error() != mensaje {
		t.Fatalf("se esperaba el mensaje %q, llegó %v", mensaje, err)
	}
}

// FK al borrar: alguien asignó el rol después de que el service contó sus usuarios → 409
func TestBorrarUnRolAsignadoEsErrRolAsignado(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	rol := rolDePrueba("recepcionista")
	sinError(t, s.CrearRol(ctx, rol))
	sinError(t, s.CrearUsuario(ctx, usuarioDePrueba("ana@ejemplo.cl", rol.ID)))

	esperarNegocio(t, s.EliminarRol(ctx, rol.ID), service.ErrConflicto,
		"El rol está asignado a usuarios: quítalo de ellos antes de eliminarlo")
}

// FK al insertar: el rol no existe o se borró a la vez → 422, nunca el mensaje del correo
func TestAsignarUnRolInexistenteEsErrRolInexistente(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	u := usuarioDePrueba("ana@ejemplo.cl")
	sinError(t, s.CrearUsuario(ctx, u))

	u.RolIDs = []uuid.UUID{uuid.New()}
	esperarNegocio(t, s.ActualizarUsuario(ctx, u), service.ErrValidacion, "El rol no existe")
	esperarNegocio(t, s.CrearUsuario(ctx, usuarioDePrueba("beto@ejemplo.cl", uuid.New())), service.ErrValidacion, "El rol no existe")
}

// 23505 con el mensaje de la constraint que se violó
func TestUnicoRepetidoTraeElMensajeDeSuConstraint(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, s.CrearUsuario(ctx, usuarioDePrueba("ana@ejemplo.cl")))
	sinError(t, s.CrearRol(ctx, rolDePrueba("recepcionista")))

	esperarNegocio(t, s.CrearUsuario(ctx, usuarioDePrueba("ANA@ejemplo.cl")), service.ErrConflicto, "Ya existe un usuario con ese correo")
	esperarNegocio(t, s.CrearRol(ctx, rolDePrueba("recepcionista")), service.ErrConflicto, "Ya existe un rol con ese nombre")
}

// 23514, 22021 y 22P05 → 422 con un mensaje que no muestra SQL
func TestValoresQueLaBaseRechazaSonErrDatoInvalido(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	u := usuarioDePrueba("ana@ejemplo.cl")
	sinError(t, s.CrearUsuario(ctx, u))
	const mensaje = "Los datos no son válidos para la base"

	t.Run("23514 CHECK", func(t *testing.T) {
		esperarNegocio(t, s.CrearRol(ctx, rolDePrueba("No Cumple El Patron")), service.ErrValidacion, mensaje)
	})
	t.Run("22021 byte nulo en text", func(t *testing.T) {
		esperarNegocio(t, s.CrearRol(ctx, rolDePrueba("nulo\x00")), service.ErrValidacion, mensaje)
		esperarNegocio(t, s.GuardarPerfil(ctx, service.Perfil{UsuarioID: u.ID, Nombre: "Ana\x00", Apellido: "Pérez",
			ActualizadoEn: ahora}), service.ErrValidacion, mensaje)
		_, _, err := s.ListarUsuarios(ctx, service.FiltroUsuarios{Correo: "\x00", Pagina: 1, Limite: 10})
		esperarNegocio(t, err, service.ErrValidacion, mensaje)
	})
	t.Run("22P05 carácter nulo en jsonb", func(t *testing.T) {
		esperarNegocio(t, s.GuardarPerfil(ctx, service.Perfil{UsuarioID: u.ID, Nombre: "Ana", Apellido: "Pérez",
			Atributos: map[string]any{"nota": "a\x00b"}, ActualizadoEn: ahora}), service.ErrValidacion, mensaje)
	})
}

// % y _ se buscan como texto, no como comodines de LIKE
func TestFiltroDeCorreoEsLiteral(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	sinError(t, s.CrearUsuario(ctx, usuarioDePrueba("ana_b@ejemplo.cl")))
	sinError(t, s.CrearUsuario(ctx, usuarioDePrueba("anaxb@ejemplo.cl")))

	casos := map[string]int{"%": 0, "_": 1, "ana_b": 1, "ANA": 2, "a%b": 0}
	for filtro, esperado := range casos {
		lista, total, err := s.ListarUsuarios(ctx, service.FiltroUsuarios{Correo: filtro, Pagina: 1, Limite: 10})
		sinError(t, err)
		if total != esperado || len(lista) != esperado {
			t.Fatalf("filtro %q: se esperaban %d, llegaron %d (total %d)", filtro, esperado, len(lista), total)
		}
	}
}

// Si el seed falla a medias no queda nada, y al quitar la causa se carga completo
func TestSeedEnTransaccionNoDejaNadaSiFalla(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	// Un usuario con el correo del tercer usuario del seed hace fallar la carga a medias
	estorbo := usuarioDePrueba(memoria.UsuariosSeed[2].Correo)
	sinError(t, s.CrearUsuario(ctx, estorbo))

	err := s.EnTransaccion(ctx, func(tx *Postgres) error { return memoria.CargarSeed(ctx, tx, bcrypt.MinCost) })
	esperarError(t, err, service.ErrConflicto)
	_, err = s.BuscarRolPorNombre(ctx, service.RolAdministrador)
	esperarError(t, err, service.ErrNoEncontrado)
	if _, err := s.ObtenerUsuario(ctx, memoria.IDUsuarioAdmin); !errors.Is(err, service.ErrNoEncontrado) {
		t.Fatalf("no debía quedar el administrador del seed: %v", err)
	}
	roles, err := s.ListarRoles(ctx)
	sinError(t, err)
	if len(roles) != 0 {
		t.Fatalf("no debía quedar ningún rol del seed, hay %d", len(roles))
	}
}

// Un administrador cambia el correo de un usuario mientras ese usuario cambia su contraseña:
// ActualizarUsuario ya no escribe el hash, así que la contraseña nueva nunca se pierde
func TestPatchDelAdminNoPisaUnCambioDeContrasena(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	llave, err := tokens.GenerarLlave()
	sinError(t, err)
	reloj := func() time.Time { return ahora }
	sesiones, err := service.NuevoSesiones(s, s, tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute), bcrypt.MinCost, reloj)
	sinError(t, err)
	usuarios := service.NuevoUsuarios(s, s, bcrypt.MinCost, reloj)

	inicial, err := bcrypt.GenerateFromPassword([]byte("clave-inicial"), bcrypt.MinCost)
	sinError(t, err)
	u := usuarioDePrueba("ana@ejemplo.cl")
	u.HashContrasena = inicial
	sinError(t, s.CrearUsuario(ctx, u))
	deAna := service.ConSesion(ctx, service.Sesion{UsuarioID: u.ID})
	correos := []string{"ana@ejemplo.cl", "ana.perez@ejemplo.cl"}

	for intento := range 30 {
		sinError(t, s.CambiarContrasena(ctx, u.ID, inicial, ahora))
		correo := correos[intento%2]

		var wg sync.WaitGroup
		salida := make(chan struct{})
		var errAdmin, errCambio error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-salida
			_, errAdmin = usuarios.Actualizar(ctx, u.ID, service.CambiosUsuario{Correo: &correo})
		}()
		go func() {
			defer wg.Done()
			<-salida
			errCambio = sesiones.CambiarContrasena(deAna, "clave-inicial", "clave-nueva-segura")
		}()
		close(salida)
		wg.Wait()

		sinError(t, errAdmin)
		sinError(t, errCambio)
		guardado, err := s.ObtenerUsuario(ctx, u.ID)
		sinError(t, err)
		if bcrypt.CompareHashAndPassword(guardado.HashContrasena, []byte("clave-nueva-segura")) != nil {
			t.Fatalf("intento %d: el cambio del administrador pisó la contraseña nueva", intento)
		}
		if guardado.Correo != correo {
			t.Fatalf("intento %d: el correo debía quedar en %q, quedó %q", intento, correo, guardado.Correo)
		}
	}
}
