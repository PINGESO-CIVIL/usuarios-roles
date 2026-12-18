package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// nombreCookie es la cookie de sesión que fija POST /api/sesiones
const nombreCookie = "sesion"

// cliente habla con la API como un navegador: guarda la cookie de sesión y la reenvía
// No usa cookiejar porque la cookie es Secure y la API del e2e corre en http
type cliente struct {
	http   *http.Client
	cookie string // valor de la cookie de sesión, vacío si no hay sesión
	bearer string // token para Authorization: Bearer, como lo usan otros servicios
	// requestID va en X-Request-Id, como lo manda el gateway, vacío deja que la API asigne uno
	requestID string
	// origen va en la cabecera Origin, como la manda el navegador, vacío no la envía
	origen string
	// base reemplaza la URL de la API, por ejemplo para pasar por un proxy, vacía usa urlAPI
	base string
}

func nuevoCliente() *cliente {
	return &cliente{http: &http.Client{Timeout: 30 * time.Second}}
}

// respuesta es lo que devolvió la API
type respuesta struct {
	estado    int
	cuerpo    []byte
	cabeceras http.Header
	cookies   []*http.Cookie
}

// llamar envía una petición; cuerpo se codifica en JSON si no es nil
func (c *cliente) llamar(t *testing.T, metodo, ruta string, cuerpo any) respuesta {
	t.Helper()
	r, err := c.hacer(metodo, ruta, cuerpo)
	if err != nil {
		t.Fatalf("%s %s: %v", metodo, ruta, err)
	}
	return r
}

// copia es otro cliente con la misma sesión, para hacer llamadas desde varias goroutines
func (c *cliente) copia() *cliente {
	return &cliente{http: c.http, cookie: c.cookie, bearer: c.bearer, requestID: c.requestID, origen: c.origen, base: c.base}
}

// hacer es llamar sin testing.T, para usarlo desde goroutines
func (c *cliente) hacer(metodo, ruta string, cuerpo any) (respuesta, error) {
	var datos io.Reader
	if cuerpo != nil {
		codificado, err := json.Marshal(cuerpo)
		if err != nil {
			return respuesta{}, err
		}
		datos = bytes.NewReader(codificado)
	}
	base := urlAPI
	if c.base != "" {
		base = c.base
	}
	pedido, err := http.NewRequest(metodo, base+ruta, datos)
	if err != nil {
		return respuesta{}, err
	}
	if cuerpo != nil {
		pedido.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != "" {
		pedido.AddCookie(&http.Cookie{Name: nombreCookie, Value: c.cookie})
	}
	if c.bearer != "" {
		pedido.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	if c.requestID != "" {
		pedido.Header.Set("X-Request-Id", c.requestID)
	}
	if c.origen != "" {
		pedido.Header.Set("Origin", c.origen)
	}
	resp, err := c.http.Do(pedido)
	if err != nil {
		return respuesta{}, err
	}
	defer resp.Body.Close()
	leido, err := io.ReadAll(resp.Body)
	if err != nil {
		return respuesta{}, err
	}
	for _, k := range resp.Cookies() {
		if k.Name != nombreCookie {
			continue
		}
		if k.MaxAge < 0 || k.Value == "" {
			c.cookie = ""
		} else {
			c.cookie = k.Value
		}
	}
	return respuesta{estado: resp.StatusCode, cuerpo: leido, cabeceras: resp.Header, cookies: resp.Cookies()}, nil
}

// iniciarSesion hace el login y deja la cookie guardada en el cliente
func (c *cliente) iniciarSesion(t *testing.T, correo, contrasena string) respuesta {
	t.Helper()
	return c.llamar(t, http.MethodPost, "/api/sesiones", map[string]string{"correo": correo, "contrasena": contrasena})
}

// esperar falla la prueba si el estado no es el esperado; los errores deben venir en RFC 9457
func esperar(t *testing.T, r respuesta, estado int) {
	t.Helper()
	if r.estado != estado {
		t.Fatalf("se esperaba %d y llegó %d: %s", estado, r.estado, r.cuerpo)
	}
	if estado >= 400 && !strings.HasPrefix(r.cabeceras.Get("Content-Type"), "application/problem+json") {
		t.Fatalf("un error debe venir como application/problem+json, llegó %q", r.cabeceras.Get("Content-Type"))
	}
}

// leer decodifica el cuerpo JSON de la respuesta
func leer[T any](t *testing.T, r respuesta) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.cuerpo, &v); err != nil {
		t.Fatalf("cuerpo no es el JSON esperado: %v\n%s", err, r.cuerpo)
	}
	return v
}

// cookieSesion devuelve la cookie de sesión que fijó la respuesta, o nil
func (r respuesta) cookieSesion() *http.Cookie {
	for _, k := range r.cookies {
		if k.Name == nombreCookie {
			return k
		}
	}
	return nil
}
