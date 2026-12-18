package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImprimirContrato(t *testing.T) {
	var salida bytes.Buffer
	if err := ejecutar(context.Background(), []string{"openapi"}, &salida); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	contrato := salida.String()
	for _, esperado := range []string{
		"openapi: 3.1", "/healthz", "/readyz", "/api/sesiones", "/.well-known/jwks.json",
		"/api/usuarios/{id}/roles", "/api/usuarios/{id}/perfil", "/api/roles/{id}", "/api/permisos",
		"x-permiso: usuarios:administrar", "cookieSesion",
	} {
		if !strings.Contains(contrato, esperado) {
			t.Fatalf("el contrato no contiene %q", esperado)
		}
	}
}

func TestEscribirContratoEnArchivo(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "openapi.yaml")
	if err := ejecutar(context.Background(), []string{"openapi", ruta}, &bytes.Buffer{}); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer el contrato: %v", err)
	}
	if !strings.Contains(string(contenido), "openapi: 3.1") {
		t.Fatal("el archivo no contiene un contrato OpenAPI 3.1")
	}
}

// variablesDelServicio son todas las variables que lee config.Cargar
var variablesDelServicio = []string{
	"API_PORT", "API_ENV", "DATABASE_URL", "FRONTEND_URL", "TZ",
	"JWT_EMISOR", "JWT_AUDIENCIA", "JWT_TTL", "JWT_LLAVE_PRIVADA_ARCHIVO", "ORIGENES_PERMITIDOS",
}

// definirEntornoValido deja una configuración completa de pruebas, con API_ENV=test
func definirEntornoValido(t *testing.T) {
	t.Helper()
	t.Setenv("API_PORT", "0") // puerto 0: el sistema elige uno libre
	t.Setenv("API_ENV", "test")
	t.Setenv("DATABASE_URL", "postgres://usuario:clave@localhost:1/base")
	t.Setenv("FRONTEND_URL", "http://localhost:5160")
	t.Setenv("TZ", "America/Santiago")
	t.Setenv("JWT_EMISOR", "pingeso-identidad")
	t.Setenv("JWT_AUDIENCIA", "pingeso")
	t.Setenv("JWT_TTL", "15m")
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", escribirLlaveDePrueba(t))
	t.Setenv("ORIGENES_PERMITIDOS", "")
}

func TestLevantarServidorFallaSinConfiguracion(t *testing.T) {
	for _, variable := range variablesDelServicio {
		t.Setenv(variable, "")
	}
	if err := ejecutar(context.Background(), nil, &bytes.Buffer{}); err == nil {
		t.Fatal("se esperaba error por configuración faltante")
	}
}

func TestLevantarServidorFallaConDatabaseURLInvalida(t *testing.T) {
	definirEntornoValido(t)
	t.Setenv("DATABASE_URL", "esto-no-es-una-url://")

	if err := ejecutar(context.Background(), nil, &bytes.Buffer{}); err == nil {
		t.Fatal("se esperaba error por DATABASE_URL inválida")
	}
}

// MF-35: un origen inválido o con comodín en ORIGENES_PERMITIDOS impide arrancar
func TestLevantarServidorFallaConOrigenesInvalidos(t *testing.T) {
	for _, valor := range []string{"*", "http://localhost:5160/"} {
		t.Run(valor, func(t *testing.T) {
			definirEntornoValido(t)
			t.Setenv("ORIGENES_PERMITIDOS", valor)

			err := ejecutar(context.Background(), nil, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), "ORIGENES_PERMITIDOS") {
				t.Fatalf("se esperaba un error que nombre ORIGENES_PERMITIDOS, llegó %v", err)
			}
		})
	}
}

func TestLevantarServidorFallaConLlaveInvalida(t *testing.T) {
	definirEntornoValido(t)
	ruta := filepath.Join(t.TempDir(), "rota.pem")
	if err := os.WriteFile(ruta, []byte("no es una llave"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", ruta)

	if err := ejecutar(context.Background(), nil, &bytes.Buffer{}); err == nil {
		t.Fatal("se esperaba error por llave inválida")
	}
}

func TestLevantarServidorFallaSinLlaveEnProduccion(t *testing.T) {
	definirEntornoValido(t)
	t.Setenv("API_ENV", "prod")
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", "")

	err := ejecutar(context.Background(), nil, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "JWT_LLAVE_PRIVADA_ARCHIVO") {
		t.Fatalf("en prod la llave es obligatoria, llegó: %v", err)
	}
}

func TestLevantarServidorEnDesarrolloGeneraLlave(t *testing.T) {
	definirEntornoValido(t)
	t.Setenv("API_ENV", "dev")
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", "")

	ctx, cancelar := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelar()
	if err := ejecutar(ctx, nil, &bytes.Buffer{}); err != nil {
		t.Fatalf("en dev debe arrancar sin llave: %v", err)
	}
}

func TestLevantarServidorSeCierraAlCancelar(t *testing.T) {
	definirEntornoValido(t)

	ctx, cancelar := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelar()
	if err := ejecutar(ctx, nil, &bytes.Buffer{}); err != nil {
		t.Fatalf("el servidor debía cerrarse sin error, llegó: %v", err)
	}
}

func TestLogsDeArranqueNoExponenSecretos(t *testing.T) {
	const claveBD = "ClaveSecretaBD-MF31!"

	anterior := slog.Default()
	t.Cleanup(func() { slog.SetDefault(anterior) })

	rutaPEM := escribirLlaveDePrueba(t)
	contenidoPEM, err := os.ReadFile(rutaPEM)
	if err != nil {
		t.Fatal(err)
	}
	lineasPEM := strings.Split(strings.TrimSpace(string(contenidoPEM)), "\n")
	fragmentoPEM := lineasPEM[1]

	var salida bytes.Buffer

	// Caso 1: arranque y cierre normal con llave PEM y DATABASE_URL con contraseña
	definirEntornoValido(t)
	t.Setenv("DATABASE_URL", "postgres://usuario:"+claveBD+"@localhost:1/base")
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", rutaPEM)

	ctx, cancelar := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelar()
	if err := ejecutar(ctx, nil, &salida); err != nil {
		t.Fatalf("no se esperaba error al arrancar: %v", err)
	}

	// Caso 2: error al parsear DATABASE_URL con contraseña
	t.Setenv("DATABASE_URL", "postgres://usuario:"+claveBD+"@localhost:puerto-malo/base")
	if err := ejecutar(context.Background(), nil, &salida); err != nil {
		slog.Error("el servicio terminó con error", "error", err)
	}

	// Caso 3: error con llave PEM cuyo contenido no debe aparecer en el log
	t.Setenv("DATABASE_URL", "postgres://usuario:"+claveBD+"@localhost:1/base")
	rutaMala := filepath.Join(t.TempDir(), "invalida.pem")
	const marcaPEM = "archivo pem invalido de prueba"
	if err := os.WriteFile(rutaMala, []byte(marcaPEM), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_LLAVE_PRIVADA_ARCHIVO", rutaMala)
	if err := ejecutar(context.Background(), nil, &salida); err != nil {
		slog.Error("el servicio terminó con error", "error", err)
	}

	logs := salida.String()
	for _, esperado := range []string{"llave de firma JWT lista", "servidor escuchando", "señal recibida, cerrando el servidor"} {
		if !strings.Contains(logs, esperado) {
			t.Fatalf("falta la línea de log esperada %q: %s", esperado, logs)
		}
	}
	for _, dato := range []string{claveBD, marcaPEM, fragmentoPEM, "PRIVATE KEY"} {
		if strings.Contains(logs, dato) {
			t.Fatalf("el log expone un secreto (%q): %s", dato, logs)
		}
	}
}

func TestServidorHTTPConfiguraTimeouts(t *testing.T) {
	srv := nuevoServidorHTTP("8080", http.NewServeMux())
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v, se esperaba 5s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Fatalf("los timeouts del servidor deben ser positivos: %+v", srv)
	}

	// Verifica que ReadHeaderTimeout cierra una conexión que deja las cabeceras a medias
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	srv.ReadHeaderTimeout = 60 * time.Millisecond
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// Cabecera incompleta: falta el \r\n final
	if _, err := conn.Write([]byte("GET /healthz HTTP/1.1\r\nHost: localhost\r\n")); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 128)
	_, err = conn.Read(buf)
	if err == nil {
		t.Fatal("se esperaba que el servidor cerrara la conexión por ReadHeaderTimeout")
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("el cliente agotó su deadline sin que el servidor cerrara la conexión lenta")
	}
	if err != io.EOF && !strings.Contains(err.Error(), "reset") && !strings.Contains(err.Error(), "closed") {
		// Cualquier cierre de lectura del servidor antes del deadline del cliente es válido
		t.Logf("conexión cerrada como se esperaba: %v", err)
	}
}
