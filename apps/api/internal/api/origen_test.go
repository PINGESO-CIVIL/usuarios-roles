package api

import (
	"net/http"
	"testing"
)

// Una operación que cambia datos con la cookie de sesión solo se acepta desde un origen permitido
func TestOrigenAjenoConCookieEs403(t *testing.T) {
	s := nuevoServidorPrueba(t, opcionesServidor{origenesPermitidos: []string{"http://localhost:5160/"}})
	cookie := s.iniciarSesion("admin@dev.local", "admin-dev-local")
	cambio := map[string]string{"nombre": "Ada", "apellido": "Lovelace"}
	ruta := rutaAdmin + "/perfil"

	casos := []struct {
		nombre  string
		header  map[string]string
		cookie  bool
		bearer  bool
		metodo  string
		esperar int
	}{
		{"desde el frontend", map[string]string{"Origin": "http://localhost:5160"}, true, false, http.MethodPut, http.StatusOK},
		{"mismo origen con otra capitalización", map[string]string{"Origin": "HTTP://LOCALHOST:5160"}, true, false, http.MethodPut, http.StatusOK},
		{"sin Origin, como curl", nil, true, false, http.MethodPut, http.StatusOK},
		{"desde otro sitio", map[string]string{"Origin": "https://malicioso.example"}, true, false, http.MethodPut, http.StatusForbidden},
		{"otro puerto es otro origen", map[string]string{"Origin": "http://localhost:6666"}, true, false, http.MethodPut, http.StatusForbidden},
		{"Origin null", map[string]string{"Origin": "null"}, true, false, http.MethodPut, http.StatusForbidden},
		{"sin Origin pero cross-site", map[string]string{"Sec-Fetch-Site": "cross-site"}, true, false, http.MethodPut, http.StatusForbidden},
		{"otro sitio sin cookie, con Bearer", map[string]string{"Origin": "https://otro-servicio.example"}, false, true, http.MethodPut, http.StatusOK},
		{"otro sitio, solo lectura", map[string]string{"Origin": "https://malicioso.example"}, true, false, http.MethodGet, http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := peticion{metodo: c.metodo, ruta: ruta, header: c.header}
			if c.metodo == http.MethodPut {
				p.cuerpo = cambio
			}
			if c.cookie {
				p.cookie = cookie
			}
			if c.bearer {
				p.token = cookie.Value
			}
			s.llamar(p).esperar(c.esperar)
		})
	}
}

// MF-35: cerrar sesión con la cookie desde cada origen permitido, desde el mismo origen detrás
// del spa-server y desde un origen ajeno
func TestCerrarSesionSegunOrigen(t *testing.T) {
	s := nuevoServidorPrueba(t, opcionesServidor{
		origenesPermitidos: []string{"http://localhost:5160", "http://127.0.0.1:5160"},
	})
	casos := []struct {
		nombre  string
		header  map[string]string
		cookie  bool
		esperar int
	}{
		{"desde localhost", map[string]string{"Origin": "http://localhost:5160"}, true, http.StatusNoContent},
		{"desde 127.0.0.1", map[string]string{"Origin": "http://127.0.0.1:5160"}, true, http.StatusNoContent},
		{"desde un origen no permitido", map[string]string{"Origin": "http://127.0.0.1:6666"}, true, http.StatusForbidden},
		{
			"mismo origen detrás del spa-server",
			map[string]string{"Origin": "https://app.ejemplo.cl", "Host": "app.ejemplo.cl", "X-Forwarded-Proto": "https"},
			true, http.StatusNoContent,
		},
		{
			"mismo origen detrás del spa-server, sin TLS",
			map[string]string{"Origin": "http://192.168.1.20:5160", "Host": "192.168.1.20:5160", "X-Forwarded-Proto": "http"},
			true, http.StatusNoContent,
		},
		{
			"mismo host con otro esquema",
			map[string]string{"Origin": "https://app.ejemplo.cl", "Host": "app.ejemplo.cl", "X-Forwarded-Proto": "http"},
			true, http.StatusForbidden,
		},
		{
			"X-Forwarded-Proto desconocido no cambia el esquema",
			map[string]string{"Origin": "ftp://app.ejemplo.cl", "Host": "app.ejemplo.cl", "X-Forwarded-Proto": "ftp"},
			true, http.StatusForbidden,
		},
		{
			"mismo origen sin proxy",
			map[string]string{"Origin": "http://api.interna:8080", "Host": "api.interna:8080"},
			true, http.StatusNoContent,
		},
		{"Bearer sin cookie desde un origen no permitido", map[string]string{"Origin": "https://otro.example"}, false, http.StatusNoContent},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := peticion{metodo: http.MethodDelete, ruta: "/api/sesiones/actual", header: c.header}
			cookie := s.iniciarSesion("admin@dev.local", "admin-dev-local")
			if c.cookie {
				p.cookie = cookie
			} else {
				p.token = cookie.Value
			}
			s.llamar(p).esperar(c.esperar)
		})
	}
}

func TestOrigenSinConfigurarNoRevisa(t *testing.T) {
	s := nuevoServidorPrueba(t)
	cookie := s.iniciarSesion("admin@dev.local", "admin-dev-local")
	s.llamar(peticion{
		metodo: http.MethodPut, ruta: rutaAdmin + "/perfil", cookie: cookie,
		cuerpo: map[string]string{"nombre": "Ada", "apellido": "Lovelace"},
		header: map[string]string{"Origin": "https://malicioso.example"},
	}).esperar(http.StatusOK)
}

func TestOrigenDe(t *testing.T) {
	for entrada, esperado := range map[string]string{
		"http://localhost:5160":             "http://localhost:5160",
		"http://localhost:5160/":            "http://localhost:5160",
		" https://App.Ejemplo.cl/ruta?x=1 ": "https://app.ejemplo.cl",
		"":                                  "",
		"null":                              "",
		"://mal":                            "",
	} {
		if got := origenDe(entrada); got != esperado {
			t.Errorf("origenDe(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}
