package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
)

// sesionesConReloj arma el service de sesiones con un reloj que la prueba puede adelantar
func sesionesConReloj(t *testing.T, ahora *time.Time) *service.Sesiones {
	t.Helper()
	e := nuevoEntorno(t)
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	s, err := service.NuevoSesiones(e.almacen, e.almacen, emisor, bcrypt.MinCost, func() time.Time { return *ahora })
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFuerzaBrutaBloqueaElCorreo(t *testing.T) {
	ahora := instante
	s := sesionesConReloj(t, &ahora)
	ctx := context.Background()

	// Cuatro fallos todavía permiten entrar con la contraseña correcta, y eso reinicia la cuenta
	for range 4 {
		_, err := s.Iniciar(ctx, "admin@dev.local", "incorrecta")
		esperar(t, err, service.ErrCredenciales)
	}
	if _, err := s.Iniciar(ctx, "admin@dev.local", "admin-dev-local"); err != nil {
		t.Fatalf("con 4 fallos todavía debía entrar: %v", err)
	}

	// Cinco fallos seguidos bloquean, aunque después venga la contraseña correcta
	for range 5 {
		_, err := s.Iniciar(ctx, "Admin@Dev.Local", "incorrecta")
		esperar(t, err, service.ErrCredenciales)
	}
	_, err := s.Iniciar(ctx, "admin@dev.local", "admin-dev-local")
	esperar(t, err, service.ErrDemasiadosIntentos)

	// Otro correo no se ve afectado
	if _, err := s.Iniciar(ctx, "operador@dev.local", "operador-dev-local"); err != nil {
		t.Fatalf("el bloqueo es por correo: %v", err)
	}

	// Pasado el bloqueo vuelve a entrar
	ahora = ahora.Add(15*time.Minute + time.Second)
	if _, err := s.Iniciar(ctx, "admin@dev.local", "admin-dev-local"); err != nil {
		t.Fatalf("después del bloqueo debía entrar: %v", err)
	}
}

// Un correo que no existe se bloquea igual, así el 429 no revela qué correos están registrados
func TestFuerzaBrutaNoRevelaSiElCorreoExiste(t *testing.T) {
	ahora := instante
	s := sesionesConReloj(t, &ahora)
	ctx := context.Background()
	for range 5 {
		_, err := s.Iniciar(ctx, "nadie@ejemplo.cl", "incorrecta")
		esperar(t, err, service.ErrCredenciales)
	}
	_, err := s.Iniciar(ctx, "nadie@ejemplo.cl", "incorrecta")
	esperar(t, err, service.ErrDemasiadosIntentos)
}

// Los fallos espaciados más que la ventana no se acumulan
func TestFuerzaBrutaVentanaDeIntentos(t *testing.T) {
	ahora := instante
	s := sesionesConReloj(t, &ahora)
	ctx := context.Background()
	for range 4 {
		_, err := s.Iniciar(ctx, "admin@dev.local", "incorrecta")
		esperar(t, err, service.ErrCredenciales)
	}
	ahora = ahora.Add(16 * time.Minute)
	for range 4 {
		_, err := s.Iniciar(ctx, "admin@dev.local", "incorrecta")
		esperar(t, err, service.ErrCredenciales)
	}
	if _, err := s.Iniciar(ctx, "admin@dev.local", "admin-dev-local"); err != nil {
		t.Fatalf("los fallos de la ventana anterior no debían contar: %v", err)
	}
}

// Con muchos correos distintos, los que ya no importan se limpian y el límite sigue funcionando
func TestFuerzaBrutaLimpiaCorreosViejos(t *testing.T) {
	ahora := instante
	s := sesionesConReloj(t, &ahora)
	ctx := context.Background()
	for i := range 1100 {
		_, _ = s.Iniciar(ctx, fmt.Sprintf("correo%d@ejemplo.cl", i), "x")
		if i == 600 {
			ahora = ahora.Add(time.Hour)
		}
	}
	if _, err := s.Iniciar(ctx, "admin@dev.local", "admin-dev-local"); err != nil {
		t.Fatal(err)
	}
}
