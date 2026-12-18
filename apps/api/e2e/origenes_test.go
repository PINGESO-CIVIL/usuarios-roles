package e2e

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
)

// MF-35: cerrar sesión con la cookie desde FRONTEND_URL, desde un origen de ORIGENES_PERMITIDOS,
// desde un origen ajeno y desde el mismo origen detrás de un proxy como el spa-server
func TestCerrarSesionSegunOrigen(t *testing.T) {
	cerrar := func(t *testing.T, c *cliente, estado int) {
		t.Helper()
		esperar(t, c.iniciarSesion(t, correoAdmin, contrasenaAdmin), http.StatusOK)
		esperar(t, c.llamar(t, http.MethodDelete, "/api/sesiones/actual", nil), estado)
	}

	t.Run("desde FRONTEND_URL (localhost)", func(t *testing.T) {
		c := nuevoCliente()
		c.origen = "http://localhost:5160"
		cerrar(t, c, http.StatusNoContent)
	})
	t.Run("desde ORIGENES_PERMITIDOS (127.0.0.1)", func(t *testing.T) {
		c := nuevoCliente()
		c.origen = "http://127.0.0.1:5160"
		cerrar(t, c, http.StatusNoContent)
	})
	t.Run("desde un origen no permitido", func(t *testing.T) {
		c := nuevoCliente()
		c.origen = "http://127.0.0.1:6666"
		cerrar(t, c, http.StatusForbidden)
	})
	t.Run("Bearer sin cookie desde un origen no permitido", func(t *testing.T) {
		c := nuevoCliente()
		esperar(t, c.iniciarSesion(t, correoAdmin, contrasenaAdmin), http.StatusOK)
		servicio := nuevoCliente()
		servicio.bearer = c.cookie
		servicio.origen = "https://otro-servicio.example"
		esperar(t, servicio.llamar(t, http.MethodDelete, "/api/sesiones/actual", nil), http.StatusNoContent)
	})
	t.Run("mismo origen detrás de un proxy como el spa-server", func(t *testing.T) {
		destino, err := url.Parse(urlAPI)
		if err != nil {
			t.Fatal(err)
		}
		// Igual que apps/web/spa-server: X-Forwarded-* y el Host del navegador
		proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(destino)
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		}})
		defer proxy.Close()

		c := nuevoCliente()
		c.base = proxy.URL
		c.origen = proxy.URL // un puerto que no está en ninguna lista: pasa por ser el mismo origen
		cerrar(t, c, http.StatusNoContent)

		ajeno := nuevoCliente()
		ajeno.base = proxy.URL
		ajeno.origen = "http://localhost:6666"
		cerrar(t, ajeno, http.StatusForbidden)
	})
}
