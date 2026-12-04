package api

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestLogsNoExponenContrasenasNiTokens(t *testing.T) {
	var salida bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&salida, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	s := nuevoServidorPrueba(t, opcionesServidor{registrarDev: true})

	const (
		claveFallida  = "ClaveFallida-MF31!"
		claveNueva    = "ClaveNueva-MF31!"
		claveCambiada = "ClaveCambiada-MF31!"
		bearerFalso   = "BearerFalso-MF31"
		cookieFalsa   = "CookieFalsa-MF31"
	)

	// Login fallido y login exitoso del seed
	s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones", cuerpo: map[string]string{
		"correo": "admin@dev.local", "contrasena": claveFallida,
	}}).esperar(http.StatusUnauthorized)
	cookieAdmin := s.comoAdmin()

	// Alta de usuario y login con contraseña nueva
	s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/usuarios", cookie: cookieAdmin, cuerpo: map[string]any{
		"correo": "logs@ejemplo.cl", "contrasena": claveNueva,
	}}).esperar(http.StatusCreated)
	cookieUsuario := s.iniciarSesion("logs@ejemplo.cl", claveNueva)

	// Llamadas autenticadas con cookie, Bearer y renovación
	s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/sesiones/actual", cookie: cookieUsuario}).esperar(http.StatusOK)
	s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/sesiones/actual", token: cookieUsuario.Value}).esperar(http.StatusOK)
	s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/sesiones/actual/contrasena", cookie: cookieUsuario, cuerpo: map[string]string{
		"contrasena_actual": claveNueva, "contrasena_nueva": claveCambiada,
	}}).esperar(http.StatusNoContent)
	s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones/actual/renovacion", cookie: cookieUsuario}).esperar(http.StatusOK)

	// Token de prueba dev y tokens rechazados
	devResp := s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/dev/tokens", cuerpo: map[string]any{
		"roles": []string{"operador"},
	}}).esperar(http.StatusOK).json()
	tokenDev, _ := devResp["token"].(string)

	s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/sesiones/actual", token: bearerFalso}).esperar(http.StatusUnauthorized)
	s.llamar(peticion{
		metodo: http.MethodGet,
		ruta:   "/api/sesiones/actual",
		cookie: &http.Cookie{Name: "sesion", Value: cookieFalsa},
	}).esperar(http.StatusUnauthorized)
	s.llamar(peticion{metodo: http.MethodDelete, ruta: "/api/sesiones/actual", cookie: cookieUsuario}).esperar(http.StatusNoContent)

	// Fuerza un log real de slog.Error para comprobar que el logger capturado funciona
	_ = traducirError(errors.New("error interno simulado"))

	logs := salida.String()
	if !strings.Contains(logs, "error interno simulado") {
		t.Fatalf("no se capturó el log esperado: %q", logs)
	}

	prohibidos := []string{
		claveFallida,
		"admin-dev-local",
		claveNueva,
		claveCambiada,
		cookieAdmin.Value,
		cookieUsuario.Value,
		tokenDev,
		bearerFalso,
		cookieFalsa,
		"eyJ",
		"Set-Cookie",
		"Authorization",
	}
	for _, secreto := range prohibidos {
		if secreto != "" && strings.Contains(logs, secreto) {
			t.Fatalf("los logs contienen un dato sensible (%q): %s", secreto, logs)
		}
	}
}
