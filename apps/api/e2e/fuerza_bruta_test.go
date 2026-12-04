package e2e

import (
	"net/http"
	"testing"
)

// Escenario de fuerza bruta: después de 5 intentos fallidos con el mismo correo, el siguiente intento
// responde 429 aunque traiga la contraseña correcta, y otro correo puede seguir entrando
func TestFuerzaBrutaBloqueaElCorreo(t *testing.T) {
	rep := nuevoReporte("fuerza-bruta",
		"Escenario: intentos fallidos de login",
		"Protege MF-11: un correo con 5 fallos seguidos queda bloqueado 15 minutos.")
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	rep.seccion("Preparación")
	const correo, contrasena = "victima@ejemplo.cl", "clave-de-la-victima"
	r := admin.llamar(t, http.MethodPost, "/api/usuarios", map[string]any{"correo": correo, "contrasena": contrasena})
	rep.paso("crear la cuenta", r)
	esperar(t, r, http.StatusCreated)

	rep.seccion("Intentos")
	atacante := nuevoCliente()
	estados := make([]int, 5)
	for i := range estados {
		r := atacante.iniciarSesion(t, correo, "no-es-la-clave")
		estados[i] = r.estado
	}
	rep.conteo("5 intentos con una contraseña incorrecta", estados)
	if obtenido := contarEstados(estados); obtenido != "5 × 401" {
		t.Errorf("se esperaba 5 × 401, llegó %s", obtenido)
	}

	r = nuevoCliente().iniciarSesion(t, correo, contrasena)
	rep.paso("intento con la contraseña correcta", r)
	esperar(t, r, http.StatusTooManyRequests)

	r = nuevoCliente().iniciarSesion(t, "nadie@ejemplo.cl", "no-es-la-clave")
	rep.paso("otro correo sigue respondiendo normal", r)
	esperar(t, r, http.StatusUnauthorized)

	rep.comparar(t)
}
