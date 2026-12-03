package api

import (
	"net/http"
	"strings"
	"testing"
)

// Códigos HTTP de la renovación y el cambio de contraseña reales, y del límite de 72 bytes

func TestCambioDeContrasenaConLaActualIncorrectaEs422(t *testing.T) {
	s := nuevoServidorPrueba(t)
	cookie := s.comoUsuario()

	r := s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/sesiones/actual/contrasena", cookie: cookie,
		cuerpo: map[string]string{"contrasena_actual": "no-es-la-mia", "contrasena_nueva": "otra-clave-larga"}}).
		esperar(http.StatusUnprocessableEntity)
	if !strings.Contains(r.Body.String(), "La contraseña actual no es correcta") {
		t.Fatalf("mensaje inesperado: %s", r.Body.String())
	}
	// 37 ñ son 37 caracteres (pasan el contrato) pero 74 bytes: la rechaza el service
	s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/sesiones/actual/contrasena", cookie: cookie,
		cuerpo: map[string]string{"contrasena_actual": "usuario-dev-local", "contrasena_nueva": strings.Repeat("ñ", 37)}}).
		esperar(http.StatusUnprocessableEntity)

	s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/sesiones/actual/contrasena", cookie: cookie,
		cuerpo: map[string]string{"contrasena_actual": "usuario-dev-local", "contrasena_nueva": "otra-clave-larga"}}).
		esperar(http.StatusNoContent)
	s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones", cuerpo: map[string]string{
		"correo": "usuario@dev.local", "contrasena": "usuario-dev-local",
	}}).esperar(http.StatusUnauthorized)
	s.iniciarSesion("usuario@dev.local", "otra-clave-larga")
}

func TestRenovacionDeUnaCuentaBloqueadaEs401SinCookie(t *testing.T) {
	s := nuevoServidorPrueba(t)
	usuario := s.comoUsuario()
	admin := s.comoAdmin()

	s.llamar(peticion{metodo: http.MethodPatch, ruta: "/api/usuarios/cccccccc-cccc-4ccc-8ccc-cccccccccccc", cookie: admin,
		cuerpo: map[string]string{"estado": "bloqueado"}}).esperar(http.StatusOK)

	r := s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones/actual/renovacion", cookie: usuario}).
		esperar(http.StatusUnauthorized)
	if c := r.Result().Cookies(); len(c) != 0 {
		t.Fatalf("una renovación rechazada no debe fijar cookie: %v", c)
	}
	s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/sesiones/actual/contrasena", cookie: usuario,
		cuerpo: map[string]string{"contrasena_actual": "usuario-dev-local", "contrasena_nueva": "otra-clave-larga"}}).
		esperar(http.StatusUnauthorized)
}

func TestLoginConMasDe72BytesEs401(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	contrasena := strings.Repeat("ñ", 36) // 72 bytes
	s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/usuarios", cookie: admin, cuerpo: map[string]any{
		"correo": "enie@ejemplo.cl", "contrasena": contrasena,
	}}).esperar(http.StatusCreated)

	s.iniciarSesion("enie@ejemplo.cl", contrasena)
	r := s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones", cuerpo: map[string]string{
		"correo": "enie@ejemplo.cl", "contrasena": contrasena + "EXTRA",
	}}).esperar(http.StatusUnauthorized)
	if !strings.Contains(r.Body.String(), "Correo o contraseña incorrectos") {
		t.Fatalf("debe ser el mismo 401 genérico: %s", r.Body.String())
	}
}
