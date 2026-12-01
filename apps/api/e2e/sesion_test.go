package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// Cuenta del seed de desarrollo, que también se carga con API_ENV=test (docs/jwt-de-prueba.md)
const (
	correoAdmin     = "admin@dev.local"
	contrasenaAdmin = "admin-dev-local"
)

type usuarioActual struct {
	Correo   string   `json:"correo"`
	Estado   string   `json:"estado"`
	Permisos []string `json:"permisos"`
	Roles    []struct {
		Nombre string `json:"nombre"`
	} `json:"roles"`
}

// Login, sesión actual y logout con la cookie, como lo hace el navegador
func TestSesionConCookie(t *testing.T) {
	c := nuevoCliente()

	esperar(t, c.llamar(t, http.MethodGet, "/healthz", nil), http.StatusOK)
	esperar(t, c.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusUnauthorized)
	esperar(t, c.iniciarSesion(t, correoAdmin, "no-es-la-clave"), http.StatusUnauthorized)
	esperar(t, c.iniciarSesion(t, "nadie@dev.local", contrasenaAdmin), http.StatusUnauthorized)

	entrada := c.iniciarSesion(t, correoAdmin, contrasenaAdmin)
	esperar(t, entrada, http.StatusOK)
	cookie := entrada.cookieSesion()
	if cookie == nil || cookie.Value == "" {
		t.Fatal("el login debía fijar la cookie de sesión")
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("la cookie debe ser HttpOnly, Secure, SameSite=Lax y Path=/: %+v", cookie)
	}
	if strings.Contains(string(entrada.cuerpo), cookie.Value) {
		t.Fatal("el token no debe ir en el cuerpo del login")
	}
	token := cookie.Value

	actual := leer[usuarioActual](t, c.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	if actual.Correo != correoAdmin || actual.Estado != "activo" {
		t.Fatalf("sesión inesperada: %+v", actual)
	}
	if !slices.Contains(actual.Permisos, "usuarios:administrar") || len(actual.Roles) != 1 || actual.Roles[0].Nombre != "administrador" {
		t.Fatalf("el administrador debía tener su rol y sus permisos: %+v", actual)
	}

	esperar(t, c.llamar(t, http.MethodDelete, "/api/sesiones/actual", nil), http.StatusNoContent)
	if c.cookie != "" {
		t.Fatal("cerrar sesión debía borrar la cookie")
	}
	esperar(t, c.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusUnauthorized)

	// MF-28 (riesgo aceptado): cerrar sesión borra la cookie, pero el token sigue valiendo
	// hasta que vence. Si esto cambia, hay que actualizar docs/modos-de-falla.md
	otroServicio := nuevoCliente()
	otroServicio.bearer = token
	esperar(t, otroServicio.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusOK)
}
