package api

import (
	"net/http"
	"testing"
)

// Una operación que cambia datos con la cookie de sesión solo se acepta desde FRONTEND_URL
func TestOrigenAjenoConCookieEs403(t *testing.T) {
	s := nuevoServidorPrueba(t, opcionesServidor{origenFrontend: "http://localhost:5160/"})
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
