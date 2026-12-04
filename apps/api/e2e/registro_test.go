package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Escenario de registro de peticiones: cada petición deja una línea JSON con su request_id,
// y el X-Request-Id que llega se devuelve igual o, si falta, la API asigna uno
func TestCadaPeticionQuedaEnElLogConSuRequestID(t *testing.T) {
	rep := nuevoReporte("registro",
		"Escenario: una línea de log en JSON por petición",
		"Cada petición queda en el log con servicio, version, request_id, metodo, ruta, estado y duracion_ms.")

	rep.seccion("Peticiones")
	navegador := nuevoCliente()
	navegador.requestID = "e2e-registro-login"
	r := navegador.iniciarSesion(t, correoAdmin, contrasenaAdmin)
	esperar(t, r, http.StatusOK)
	rep.paso("login con X-Request-Id propio", r)
	rep.dato("la respuesta trae el mismo X-Request-Id", r.cabeceras.Get("X-Request-Id") == navegador.requestID)

	otroServicio := nuevoCliente()
	otroServicio.bearer = navegador.cookie
	otroServicio.requestID = "e2e-registro-bearer"
	r = otroServicio.llamar(t, http.MethodGet, "/api/usuarios?limite=1", nil)
	esperar(t, r, http.StatusOK)
	rep.paso("listar usuarios con Authorization: Bearer", r)

	intruso := nuevoCliente()
	intruso.requestID = "e2e-registro-fallido"
	r = intruso.iniciarSesion(t, "nadie.registro@ejemplo.cl", "clave-equivocada-del-e2e")
	esperar(t, r, http.StatusUnauthorized)
	rep.paso("login con una contraseña equivocada", r)

	r = nuevoCliente().llamar(t, http.MethodGet, "/healthz", nil)
	rep.paso("healthz sin X-Request-Id", r)
	rep.dato("la API asigna un X-Request-Id", r.cabeceras.Get("X-Request-Id") != "")

	rep.seccion("Log de la API")
	ids := []string{navegador.requestID, otroServicio.requestID, intruso.requestID}
	lineas := esperarLineasDeLog(t, ids)
	for _, id := range ids {
		l := lineas[id]
		completa := l["servicio"] == "usuarios-roles" && l["version"] != nil && l["duracion_ms"] != nil
		if !completa {
			t.Errorf("a la línea de %s le falta servicio, version o duracion_ms: %v", id, l)
		}
		rep.dato(id, fmt.Sprintf("%v %v %v, campos completos: %v", l["metodo"], l["ruta"], l["estado"], completa))
	}

	rep.comparar(t)
}

// esperarLineasDeLog lee el log de la API hasta encontrar una línea por cada request_id
// La API escribe la línea al terminar de responder, así que puede llegar un poco después
func esperarLineasDeLog(t *testing.T, ids []string) map[string]map[string]any {
	t.Helper()
	limite := time.Now().Add(3 * time.Second)
	for {
		lineas := map[string]map[string]any{}
		lector := bufio.NewScanner(strings.NewReader(leerLogAPI(t)))
		for lector.Scan() {
			var l map[string]any
			if json.Unmarshal(lector.Bytes(), &l) != nil {
				t.Fatalf("una línea del log no es JSON: %s", lector.Text())
			}
			if id, ok := l["request_id"].(string); ok {
				lineas[id] = l
			}
		}
		faltan := 0
		for _, id := range ids {
			if lineas[id] == nil {
				faltan++
			}
		}
		if faltan == 0 {
			return lineas
		}
		if time.Now().After(limite) {
			t.Fatalf("faltan %d líneas de log de las peticiones del escenario", faltan)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
