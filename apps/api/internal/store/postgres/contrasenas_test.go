package postgres

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
)

func TestCambiarContrasenaSoloCambiaElHash(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	rol := rolDePrueba("recepcionista", "reservas:operar")
	sinError(t, s.CrearRol(ctx, rol))
	u := usuarioDePrueba("ana@ejemplo.cl", rol.ID)
	u.Estado = service.EstadoBloqueado
	sinError(t, s.CrearUsuario(ctx, u))

	cuando := ahora.Add(time.Hour)
	sinError(t, s.CambiarContrasena(ctx, u.ID, []byte("hash-nuevo"), cuando))

	guardado, err := s.ObtenerUsuario(ctx, u.ID)
	sinError(t, err)
	if string(guardado.HashContrasena) != "hash-nuevo" || !guardado.ActualizadoEn.Equal(cuando) {
		t.Fatalf("se esperaba el hash nuevo y la fecha %v: %q %v", cuando, guardado.HashContrasena, guardado.ActualizadoEn)
	}
	if guardado.Estado != service.EstadoBloqueado || guardado.Correo != u.Correo {
		t.Fatalf("el estado y el correo no debían cambiar: %+v", guardado)
	}
	if len(guardado.RolIDs) != 1 || guardado.RolIDs[0] != rol.ID {
		t.Fatalf("los roles no debían cambiar: %v", guardado.RolIDs)
	}
	esperarError(t, s.CambiarContrasena(ctx, uuid.New(), []byte("x"), cuando), service.ErrNoEncontrado)
}

// Un administrador bloquea la cuenta mientras su dueño cambia la contraseña: el cambio de
// contraseña solo escribe el hash, así que el bloqueo nunca se pierde
func TestBloqueoSimultaneoConCambioDeContrasena(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	llave, err := tokens.GenerarLlave()
	sinError(t, err)
	reloj := func() time.Time { return ahora }
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	sesiones, err := service.NuevoSesiones(s, s, emisor, bcrypt.MinCost, reloj)
	sinError(t, err)
	usuarios := service.NuevoUsuarios(s, s, bcrypt.MinCost, reloj)

	inicial, err := bcrypt.GenerateFromPassword([]byte("clave-inicial"), bcrypt.MinCost)
	sinError(t, err)
	u := usuarioDePrueba("ana@ejemplo.cl")
	u.HashContrasena = inicial
	sinError(t, s.CrearUsuario(ctx, u))
	deAna := service.ConSesion(ctx, service.Sesion{UsuarioID: u.ID})
	activo, bloqueado := service.EstadoActivo, service.EstadoBloqueado

	for intento := range 20 {
		_, err := usuarios.Actualizar(ctx, u.ID, service.CambiosUsuario{Estado: &activo})
		sinError(t, err)
		sinError(t, s.CambiarContrasena(ctx, u.ID, inicial, ahora))

		var wg sync.WaitGroup
		salida := make(chan struct{})
		var errBloqueo, errCambio error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-salida
			_, errBloqueo = usuarios.Actualizar(ctx, u.ID, service.CambiosUsuario{Estado: &bloqueado})
		}()
		go func() {
			defer wg.Done()
			<-salida
			errCambio = sesiones.CambiarContrasena(deAna, "clave-inicial", "clave-nueva-segura")
		}()
		close(salida)
		wg.Wait()

		sinError(t, errBloqueo)
		// Si el bloqueo llegó primero, el cambio se rechaza porque la cuenta ya no está activa
		if errCambio != nil {
			esperarError(t, errCambio, service.ErrNoAutenticado)
		}
		guardado, err := s.ObtenerUsuario(ctx, u.ID)
		sinError(t, err)
		if guardado.Estado != service.EstadoBloqueado {
			t.Fatalf("intento %d: el bloqueo se perdió, la cuenta quedó %q", intento, guardado.Estado)
		}
	}
}
