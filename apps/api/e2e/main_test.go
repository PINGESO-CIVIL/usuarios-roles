// Paquete e2e prueba la API desde afuera: compila el binario real, lo levanta contra una base
// PostgreSQL propia y le habla por HTTP, igual que un cliente
//
// No corre con go test ./...: se activa con la opción -e2e
//
//	go test -count=1 ./e2e/ -e2e                               sin cobertura
//	go test -count=1 ./e2e/ -e2e -cobertura=../../.cobertura-e2e   con cobertura (solo Linux y macOS)
//	go test -count=1 ./e2e/ -e2e -update                       regenera los golden de testdata/
//
// Necesita TEST_DATABASE_URL con un usuario que pueda crear bases: el e2e crea desde cero la
// base usuarios_roles_e2e en ese mismo servidor y no toca la base de la URL
package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	activar    = flag.Bool("e2e", false, "corre las pruebas e2e (necesita TEST_DATABASE_URL)")
	cobertura  = flag.String("cobertura", "", "carpeta donde la API deja su cobertura (GOCOVERDIR), relativa a apps/api")
	actualizar = flag.Bool("update", false, "regenera los archivos golden de testdata/")
)

// baseE2E es la base que crea el e2e; las pruebas del store usan la de TEST_DATABASE_URL y
// borran su esquema, así que el e2e nunca la comparte
const baseE2E = "usuarios_roles_e2e"

// raizModulo es apps/api visto desde la carpeta de este paquete, donde go test ejecuta las pruebas
const raizModulo = ".."

// Etiquetas con que se compila goose, las mismas del Dockerfile.migrate
const etiquetasGoose = "no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb"

// urlAPI es la dirección de la API levantada, la usan todas las pruebas
var urlAPI string

// urlBaseE2E apunta a la base temporal creada para esta corrida
var urlBaseE2E string

// rutaLogAPI apunta al archivo donde el binario real escribe sus logs
var rutaLogAPI string

// llaveFirma es la llave con que firma la API; las pruebas la usan para fabricar tokens
// vencidos o con otra audiencia, que la API debe rechazar
var llaveFirma *rsa.PrivateKey

func TestMain(m *testing.M) {
	flag.Parse()
	if !*activar {
		fmt.Println("e2e omitido: se corre con pnpm test:e2e:api (opción -e2e)")
		return
	}
	os.Exit(ejecutar(m))
}

// ejecutar prepara todo, corre las pruebas y apaga la API; devuelve el código de salida
func ejecutar(m *testing.M) int {
	entorno, err := preparar()
	if entorno != nil {
		defer entorno.limpiar()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: no se pudo preparar:", err)
		return 1
	}
	codigo := m.Run()
	if err := entorno.apagar(); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	return codigo
}

// entornoE2E es lo que hay que apagar y borrar al terminar
type entornoE2E struct {
	temporal     string
	api          *exec.Cmd
	termino      chan error
	log          *os.File
	dirCobertura string
}

func preparar() (*entornoE2E, error) {
	urlAdmin := os.Getenv("TEST_DATABASE_URL")
	if urlAdmin == "" {
		return nil, errors.New("falta TEST_DATABASE_URL (ver la sección Pruebas e2e del README)")
	}
	temporal, err := os.MkdirTemp("", "usuarios-roles-e2e-")
	if err != nil {
		return nil, err
	}
	e := &entornoE2E{temporal: temporal}

	if *cobertura != "" {
		if !coberturaSoportada {
			return e, errors.New("la cobertura del e2e solo se mide en Linux o macOS (en Windows no se puede apagar la API con SIGTERM): usa pnpm test:e2e:api")
		}
		e.dirCobertura = *cobertura
		if !filepath.IsAbs(e.dirCobertura) {
			e.dirCobertura = filepath.Join(raizModulo, e.dirCobertura)
		}
		if e.dirCobertura, err = filepath.Abs(e.dirCobertura); err != nil {
			return e, err
		}
		// Se parte vacía para no mezclar la cobertura de una corrida anterior
		if err := os.RemoveAll(e.dirCobertura); err != nil {
			return e, err
		}
		if err := os.MkdirAll(e.dirCobertura, 0o755); err != nil {
			return e, err
		}
	}

	urlBase, err := crearBase(urlAdmin)
	if err != nil {
		return e, err
	}
	urlBaseE2E = urlBase
	if err := migrar(temporal, urlBase); err != nil {
		return e, err
	}
	binario, err := compilarAPI(temporal, e.dirCobertura != "")
	if err != nil {
		return e, err
	}
	llave, err := escribirLlave(temporal)
	if err != nil {
		return e, err
	}
	if err := e.sembrar(binario, urlBase, llave); err != nil {
		return e, err
	}
	return e, e.levantar(binario, urlBase, llave)
}

// sembrar corre el subcomando seed del binario, como el servicio seed del perfil dev de
// Docker Compose. Después la API vuelve a cargar el seed al arrancar: así el e2e también
// comprueba que cargarlo dos veces no falla ni duplica nada
func (e *entornoE2E) sembrar(binario, urlBase, llave string) error {
	seed := exec.Command(binario, "seed")
	seed.Env = e.entornoAPI("0", urlBase, llave)
	salida, err := seed.CombinedOutput()
	if err != nil {
		return fmt.Errorf("el subcomando seed falló (%v):\n%s", err, salida)
	}
	return nil
}

// entornoAPI son las variables con que corre el binario en el e2e
func (e *entornoE2E) entornoAPI(puerto, urlBase, llave string) []string {
	return append(os.Environ(),
		"API_PORT="+puerto,
		"API_ENV=test",
		"DATABASE_URL="+urlBase,
		"FRONTEND_URL=http://localhost:5160",
		"ORIGENES_PERMITIDOS=http://127.0.0.1:5160",
		"TZ=America/Santiago",
		"JWT_EMISOR=pingeso-identidad",
		"JWT_AUDIENCIA=pingeso",
		"JWT_TTL=15m",
		"JWT_LLAVE_PRIVADA_ARCHIVO="+llave,
		"GOCOVERDIR="+e.dirCobertura,
	)
}

// crearBase borra y vuelve a crear la base del e2e y devuelve su URL
func crearBase(urlAdmin string) (string, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	conexion, err := pgx.Connect(ctx, urlAdmin)
	if err != nil {
		return "", fmt.Errorf("no se pudo conectar con TEST_DATABASE_URL: %w", err)
	}
	defer conexion.Close(ctx)
	for _, sql := range []string{
		"DROP DATABASE IF EXISTS " + baseE2E + " WITH (FORCE)",
		"CREATE DATABASE " + baseE2E,
	} {
		if _, err := conexion.Exec(ctx, sql); err != nil {
			return "", fmt.Errorf("%s: %w", sql, err)
		}
	}
	u, err := url.Parse(urlAdmin)
	if err != nil {
		return "", fmt.Errorf("TEST_DATABASE_URL inválida: %w", err)
	}
	u.Path = "/" + baseE2E
	return u.String(), nil
}

// migrar compila goose desde su módulo (apps/api/herramientas/goose) y aplica las migraciones,
// igual que el contenedor migrate
func migrar(temporal, urlBase string) error {
	goose := filepath.Join(temporal, "goose"+extension())
	compilar := exec.Command("go", "build", "-tags", etiquetasGoose, "-o", goose, "github.com/pressly/goose/v3/cmd/goose")
	compilar.Dir = filepath.Join(raizModulo, "herramientas", "goose")
	compilar.Env = append(os.Environ(), "CGO_ENABLED=0")
	if err := correr(compilar); err != nil {
		return fmt.Errorf("no se pudo compilar goose: %w", err)
	}
	migraciones, err := filepath.Abs(filepath.Join(raizModulo, "db", "migrations"))
	if err != nil {
		return err
	}
	if err := correr(exec.Command(goose, "-dir", migraciones, "postgres", urlBase, "up")); err != nil {
		return fmt.Errorf("goose up falló: %w", err)
	}
	return nil
}

// compilarAPI compila el binario real; con cobertura, instrumenta todos los paquetes del módulo
func compilarAPI(temporal string, conCobertura bool) (string, error) {
	binario := filepath.Join(temporal, "api"+extension())
	argumentos := []string{"build", "-o", binario}
	if conCobertura {
		argumentos = append(argumentos, "-cover", "-coverpkg=./...")
	}
	compilar := exec.Command("go", append(argumentos, "./cmd/api")...)
	compilar.Dir = raizModulo
	if err := correr(compilar); err != nil {
		return "", fmt.Errorf("no se pudo compilar la API: %w", err)
	}
	return binario, nil
}

// escribirLlave crea una llave RSA de 2048 bits solo para esta corrida
func escribirLlave(temporal string) (string, error) {
	privada, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", err
	}
	llaveFirma = privada
	der, err := x509.MarshalPKCS8PrivateKey(privada)
	if err != nil {
		return "", err
	}
	ruta := filepath.Join(temporal, "llave.pem")
	return ruta, os.WriteFile(ruta, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600)
}

// levantar arranca la API con API_ENV=test en un puerto libre y espera a que /readyz responda 200
func (e *entornoE2E) levantar(binario, urlBase, llave string) error {
	puerto, err := puertoLibre()
	if err != nil {
		return err
	}
	rutaLogAPI = filepath.Join(e.temporal, "api.log")
	if e.log, err = os.Create(rutaLogAPI); err != nil {
		return err
	}
	e.api = exec.Command(binario)
	e.api.Stdout = e.log
	e.api.Stderr = e.log
	e.api.Env = e.entornoAPI(puerto, urlBase, llave)
	if err := e.api.Start(); err != nil {
		return fmt.Errorf("no se pudo arrancar la API: %w", err)
	}
	e.termino = make(chan error, 1)
	go func() { e.termino <- e.api.Wait() }()

	urlAPI = "http://127.0.0.1:" + puerto
	limite := time.Now().Add(30 * time.Second)
	for time.Now().Before(limite) {
		select {
		case err := <-e.termino:
			e.termino <- err
			return fmt.Errorf("la API terminó al arrancar (%v):\n%s", err, e.leerLog())
		default:
		}
		if resp, err := http.Get(urlAPI + "/readyz"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("/readyz no respondió 200 en 30 s:\n%s", e.leerLog())
}

// apagar detiene la API; en Linux y macOS con SIGTERM, para que cierre en orden y escriba
// la cobertura
func (e *entornoE2E) apagar() error {
	if e.api == nil || e.api.Process == nil {
		return nil
	}
	if err := detener(e.api.Process); err != nil {
		return fmt.Errorf("no se pudo detener la API: %w", err)
	}
	select {
	case err := <-e.termino:
		e.api = nil
		if err != nil && coberturaSoportada {
			return fmt.Errorf("la API no terminó bien (%v):\n%s", err, e.leerLog())
		}
	case <-time.After(20 * time.Second):
		return errors.New("la API no terminó 20 s después del SIGTERM")
	}
	if e.dirCobertura == "" {
		return nil
	}
	archivos, err := filepath.Glob(filepath.Join(e.dirCobertura, "covcounters.*"))
	if err != nil || len(archivos) == 0 {
		return fmt.Errorf("la API no dejó cobertura en %s", e.dirCobertura)
	}
	return nil
}

// limpiar borra lo temporal; si la API sigue viva (por un error al preparar), la mata
func (e *entornoE2E) limpiar() {
	if e.api != nil && e.api.Process != nil {
		_ = e.api.Process.Kill()
		<-e.termino
	}
	if e.log != nil {
		e.log.Close()
	}
	_ = os.RemoveAll(e.temporal)
}

func (e *entornoE2E) leerLog() string {
	contenido, _ := os.ReadFile(filepath.Join(e.temporal, "api.log"))
	return string(contenido)
}

func leerLogAPI(t *testing.T) string {
	t.Helper()
	contenido, err := os.ReadFile(rutaLogAPI)
	if err != nil {
		t.Fatalf("no se pudo leer el log de la API: %v", err)
	}
	return string(contenido)
}

// correr ejecuta un comando y, si falla, incluye su salida en el error
func correr(c *exec.Cmd) error {
	var salida bytes.Buffer
	c.Stdout = &salida
	c.Stderr = &salida
	if err := c.Run(); err != nil {
		return fmt.Errorf("%s: %w\n%s", strings.Join(c.Args, " "), err, salida.String())
	}
	return nil
}

func puertoLibre() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	_, puerto, err := net.SplitHostPort(l.Addr().String())
	return puerto, err
}

func extension() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
