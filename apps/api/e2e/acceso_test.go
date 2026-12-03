package e2e

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Rechazos de autenticación y autorización por HTTP: tokens ausentes, alterados, vencidos,
// de otra audiencia o firmados con otra llave, y llamadas sin el permiso necesario
// Protege MF-13, MF-14, MF-18, MF-20, MF-26 y MF-43
func TestRechazosDeAcceso(t *testing.T) {
	rep := nuevoReporte("acceso",
		"Rechazos de autenticación y autorización",
		"Los tokens se fabrican en la prueba con la misma llave de la API, salvo donde se indica.")
	kid := kidPublicado(t)
	valido := func() jwt.MapClaims {
		ahora := time.Now()
		return jwt.MapClaims{
			"iss": "pingeso-identidad", "aud": []string{"pingeso"}, "sub": idAdminSeed,
			"iat": ahora.Unix(), "nbf": ahora.Unix(), "exp": ahora.Add(10 * time.Minute).Unix(),
			"roles": []string{"administrador"}, "permisos": []string{"usuarios:administrar"},
		}
	}
	con := func(cambios map[string]any) jwt.MapClaims {
		c := valido()
		for k, v := range cambios {
			if v == nil {
				delete(c, k)
			} else {
				c[k] = v
			}
		}
		return c
	}
	llamarCon := func(token string) respuesta {
		c := nuevoCliente()
		c.bearer = token
		return c.llamar(t, http.MethodGet, "/api/usuarios?limite=1", nil)
	}

	rep.seccion("Autenticación (GET /api/usuarios)")
	rep.paso("sin token", nuevoCliente().llamar(t, http.MethodGet, "/api/usuarios", nil))
	conBasic := nuevoCliente()
	pedido, err := http.NewRequest(http.MethodGet, urlAPI+"/api/usuarios", nil)
	if err != nil {
		t.Fatal(err)
	}
	pedido.Header.Set("Authorization", "Basic YWRtaW46YWRtaW4=")
	resp, err := conBasic.http.Do(pedido)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	rep.dato("con Authorization: Basic", resp.StatusCode)
	rep.paso("token que no es un JWT", llamarCon("no-es-un-token"))

	control := firmar(t, llaveFirma, kid, valido())
	rep.paso("token fabricado con la llave de la API y los datos correctos (control)", llamarCon(control))
	partes := strings.Split(control, ".")
	// El contenido siempre empieza con "eyJ" ({"); se cambia un carácter y la firma deja de cuadrar
	partes[1] = "eyK" + partes[1][3:]
	rep.paso("el mismo token con el contenido alterado", llamarCon(strings.Join(partes, ".")))
	rep.paso("vencido hace una hora", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{
		"iat": time.Now().Add(-2 * time.Hour).Unix(), "nbf": time.Now().Add(-2 * time.Hour).Unix(), "exp": time.Now().Add(-time.Hour).Unix(),
	}))))
	rep.paso("sin exp", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{"exp": nil}))))
	rep.paso("emitido una hora en el futuro", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{
		"iat": time.Now().Add(time.Hour).Unix(), "nbf": time.Now().Add(time.Hour).Unix(),
	}))))
	rep.paso("con otra audiencia", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{"aud": []string{"otro-sistema"}}))))
	rep.paso("con otro emisor", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{"iss": "otro-emisor"}))))
	rep.paso("con un kid desconocido", llamarCon(firmar(t, llaveFirma, "kid-desconocido", valido())))
	otra, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rep.paso("firmado con otra llave y nuestro kid", llamarCon(firmar(t, otra, kid, valido())))
	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, valido())
	hs.Header["kid"] = kid
	firmadoHS, err := hs.SignedString([]byte("secreto-compartido"))
	if err != nil {
		t.Fatal(err)
	}
	rep.paso("firmado con HS256", llamarCon(firmadoHS))
	rep.paso("con un sub que no es UUID", llamarCon(firmar(t, llaveFirma, kid, con(map[string]any{"sub": "admin"}))))

	sinUsuario := nuevoCliente()
	sinUsuario.bearer = firmar(t, llaveFirma, kid, con(map[string]any{"sub": idInexistente}))
	rep.paso("sesión actual de un usuario que no existe", sinUsuario.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	rep.paso("login de bloqueado@dev.local, la cuenta bloqueada del seed", nuevoCliente().llamar(t, http.MethodPost, "/api/sesiones",
		map[string]string{"correo": "bloqueado@dev.local", "contrasena": "bloqueado-dev-local"}))
	rep.paso("login de bloqueado@dev.local con una contraseña incorrecta", nuevoCliente().llamar(t, http.MethodPost, "/api/sesiones",
		map[string]string{"correo": "bloqueado@dev.local", "contrasena": "otra-cosa"}))

	rep.seccion("Autorización")
	operador := sesionDe(t, correoOperador, contrasenaOperador)
	rep.paso("operador lista usuarios (falta usuarios:administrar)", operador.llamar(t, http.MethodGet, "/api/usuarios", nil))
	rep.paso("operador crea un rol (falta roles:administrar)", operador.llamar(t, http.MethodPost, "/api/roles", map[string]any{"nombre": "intruso", "permisos": []string{}}))
	usuarioFinal := sesionDe(t, correoUsuario, contrasenaUsuario)
	rep.paso("usuario asigna roles (falta roles:administrar)", usuarioFinal.llamar(t, http.MethodPut, "/api/usuarios/"+idAdminSeed+"/roles", map[string]any{"roles": []string{}}))
	rep.paso("usuario ve su sesión", usuarioFinal.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	rep.paso("token con permisos de más, pero sin roles:administrar, crea un rol", func() respuesta {
		c := nuevoCliente()
		c.bearer = firmar(t, llaveFirma, kid, con(map[string]any{"permisos": []string{"usuarios:administrar", "reservas:operar"}}))
		return c.llamar(t, http.MethodPost, "/api/roles", map[string]any{"nombre": "intruso", "permisos": []string{}})
	}())

	rep.seccion("Herramientas de desarrollo")
	rep.paso("POST /api/dev/tokens con API_ENV=test", nuevoCliente().llamar(t, http.MethodPost, "/api/dev/tokens", map[string]any{"roles": []string{"operador"}}))

	rep.comparar(t)
}

// kidPublicado lee el kid de la llave en el JWKS, como lo haría otro servicio
func kidPublicado(t *testing.T) string {
	t.Helper()
	jwks := leer[struct {
		Keys []struct {
			Kid string `json:"kid"`
		} `json:"keys"`
	}](t, nuevoCliente().llamar(t, http.MethodGet, "/.well-known/jwks.json", nil))
	if len(jwks.Keys) != 1 {
		t.Fatalf("se esperaba una llave en el JWKS, hay %d", len(jwks.Keys))
	}
	return jwks.Keys[0].Kid
}

func firmar(t *testing.T, llave *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = kid
	firmado, err := token.SignedString(llave)
	if err != nil {
		t.Fatal(err)
	}
	return firmado
}
