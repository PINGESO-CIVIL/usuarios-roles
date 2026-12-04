package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// registroEnMemoria es un logger JSON como el de main.go que escribe en un buffer
func registroEnMemoria() (*slog.Logger, *bytes.Buffer) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil)).With("servicio", "usuarios-roles", "version", "prueba")
	return logger, &salida
}

// lineasDeLog decodifica cada línea JSON del buffer
func lineasDeLog(t *testing.T, salida *bytes.Buffer) []map[string]any {
	t.Helper()
	var lineas []map[string]any
	for _, crudo := range strings.Split(strings.TrimSpace(salida.String()), "\n") {
		if crudo == "" {
			continue
		}
		var linea map[string]any
		if err := json.Unmarshal([]byte(crudo), &linea); err != nil {
			t.Fatalf("una línea del log no es JSON: %v\n%s", err, crudo)
		}
		lineas = append(lineas, linea)
	}
	return lineas
}

func TestCadaPeticionDejaUnaLineaDeLogEnJSON(t *testing.T) {
	logger, salida := registroEnMemoria()
	s := nuevoServidorPrueba(t, opcionesServidor{registro: logger})

	s.llamar(peticion{metodo: http.MethodGet, ruta: "/healthz?x=1", header: map[string]string{CabeceraRequestID: "req-123"}}).esperar(http.StatusOK)

	lineas := lineasDeLog(t, salida)
	if len(lineas) != 1 {
		t.Fatalf("se esperaba una línea de log, llegaron %d", len(lineas))
	}
	l := lineas[0]
	for campo, esperado := range map[string]any{
		"servicio": "usuarios-roles", "version": "prueba", "request_id": "req-123",
		"metodo": "GET", "ruta": "/healthz", "estado": float64(200), "level": "INFO",
	} {
		if l[campo] != esperado {
			t.Errorf("%s: se esperaba %v, llegó %v", campo, esperado, l[campo])
		}
	}
	if _, ok := l["duracion_ms"].(float64); !ok {
		t.Errorf("falta duracion_ms: %v", l)
	}
}

func TestUnErrorQuedaEnElLogConSuEstado(t *testing.T) {
	logger, salida := registroEnMemoria()
	s := nuevoServidorPrueba(t, opcionesServidor{registro: logger})

	s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/usuarios"}).esperar(http.StatusUnauthorized)

	l := lineasDeLog(t, salida)[0]
	if l["estado"] != float64(401) || l["ruta"] != "/api/usuarios" {
		t.Fatalf("línea inesperada: %v", l)
	}
}

func TestRequestIDSePropagaOSeAsignaUnoNuevo(t *testing.T) {
	s := nuevoServidorPrueba(t)

	r := s.llamar(peticion{metodo: http.MethodGet, ruta: "/healthz", header: map[string]string{CabeceraRequestID: "desde-el-gateway.1"}})
	if obtenido := r.Header().Get(CabeceraRequestID); obtenido != "desde-el-gateway.1" {
		t.Fatalf("se esperaba el mismo X-Request-Id, llegó %q", obtenido)
	}

	for _, invalido := range []string{"", "con espacios", "salto\nde linea", strings.Repeat("a", 129)} {
		r := s.llamar(peticion{metodo: http.MethodGet, ruta: "/healthz", header: map[string]string{CabeceraRequestID: invalido}})
		obtenido := r.Header().Get(CabeceraRequestID)
		if obtenido == "" || obtenido == invalido || !requestIDValido.MatchString(obtenido) {
			t.Fatalf("con %q se esperaba un X-Request-Id nuevo, llegó %q", invalido, obtenido)
		}
	}
}
