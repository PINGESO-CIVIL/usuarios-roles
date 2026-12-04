package e2e

import (
	"net/http"
	"strings"
	"testing"
)

// Verifica MF-31 contra el binario real: el log de la API nunca registra contraseñas,
// tokens JWT, cookies ni cabeceras de autorización
func TestLogsDelBinarioNoExponenSecretos(t *testing.T) {
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	const (
		claveNueva     = "ClaveE2E-MF31!"
		claveCambiada  = "ClaveNuevaE2E-MF31!"
		bearerInvalido = "BearerInvalido-MF31"
	)

	r := admin.llamar(t, http.MethodPost, "/api/usuarios", map[string]any{
		"correo": "logs-e2e@ejemplo.cl", "contrasena": claveNueva,
	})
	esperar(t, r, http.StatusCreated)

	c := nuevoCliente()
	login := c.iniciarSesion(t, "logs-e2e@ejemplo.cl", claveNueva)
	esperar(t, login, http.StatusOK)
	token := login.cookieSesion().Value

	esperar(t, c.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusOK)
	servicio := nuevoCliente()
	servicio.bearer = token
	esperar(t, servicio.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusOK)
	esperar(t, c.llamar(t, http.MethodPut, "/api/sesiones/actual/contrasena", map[string]string{
		"contrasena_actual": claveNueva, "contrasena_nueva": claveCambiada,
	}), http.StatusNoContent)

	rechazado := nuevoCliente()
	rechazado.bearer = bearerInvalido
	esperar(t, rechazado.llamar(t, http.MethodGet, "/api/sesiones/actual", nil), http.StatusUnauthorized)

	logs := leerLogAPI(t)
	for _, esperado := range []string{"llave de firma JWT lista", "servidor escuchando"} {
		if !strings.Contains(logs, esperado) {
			t.Fatalf("falta la línea de log esperada %q:\n%s", esperado, logs)
		}
	}
	for _, secreto := range []string{
		contrasenaAdmin,
		claveNueva,
		claveCambiada,
		token,
		bearerInvalido,
		"eyJ",
		"Set-Cookie",
		"Authorization",
	} {
		if strings.Contains(logs, secreto) {
			t.Fatalf("el log del binario real expone un dato sensible (%q):\n%s", secreto, logs)
		}
	}
}
