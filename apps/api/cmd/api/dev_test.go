package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/api"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/config"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// TestTokensDePruebaSoloEnDesarrollo arma el servidor igual que main para cada API_ENV
func TestTokensDePruebaSoloEnDesarrollo(t *testing.T) {
	llave, err := tokens.GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	silencioso := slog.New(slog.NewTextHandler(io.Discard, nil))

	esperado := map[string]int{"dev": http.StatusOK, "test": http.StatusNotFound, "prod": http.StatusNotFound}
	for ambiente, estado := range esperado {
		t.Run(ambiente, func(t *testing.T) {
			dep, err := armarDependencias(context.Background(), config.Configuracion{Ambiente: ambiente}, emisor, silencioso, memoria.Nueva())
			if err != nil {
				t.Fatal(err)
			}
			manejador, _ := api.NuevoServidor(dep)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/dev/tokens", strings.NewReader(`{"roles":["administrador"]}`))
			req.Header.Set("Content-Type", "application/json")
			manejador.ServeHTTP(rec, req)
			if rec.Code != estado {
				t.Fatalf("con API_ENV=%s se esperaba %d, llegó %d", ambiente, estado, rec.Code)
			}
		})
	}
}

// La credencial fija del simulador está publicada en el repositorio: solo vale con API_ENV=dev
// o test. En prod, o con un valor desconocido, responde 401 como una credencial inválida
func TestCredencialFijaDelSimuladorSoloEnDevYTest(t *testing.T) {
	llave, err := tokens.GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	silencioso := slog.New(slog.NewTextHandler(io.Discard, nil))
	catalogo := `{"permisos":[{"codigo":"documentos:leer","descripcion":"Leer",` +
		`"endpoints":[{"metodo":"GET","ruta":"/api/documentos"}]}]}`

	esperado := map[string]int{
		"dev": http.StatusOK, "test": http.StatusOK, "prod": http.StatusUnauthorized, "otro": http.StatusUnauthorized,
	}
	for ambiente, estado := range esperado {
		t.Run(ambiente, func(t *testing.T) {
			dep, err := armarDependencias(context.Background(), config.Configuracion{Ambiente: ambiente}, emisor, silencioso, memoria.Nueva())
			if err != nil {
				t.Fatal(err)
			}
			manejador, _ := api.NuevoServidor(dep)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPut, "/api/catalogos/gestor-documental", strings.NewReader(catalogo))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+simulado.CredencialGestorDocumental)
			manejador.ServeHTTP(rec, req)
			if rec.Code != estado {
				t.Fatalf("con API_ENV=%s se esperaba %d, llegó %d: %s", ambiente, estado, rec.Code, rec.Body.String())
			}
		})
	}
}

// Con API_ENV=prod no se cargan las cuentas de prueba, que tienen contraseñas públicas:
// el login con cualquiera de ellas responde 401 como un correo que no existe
func TestCuentasDePruebaNoExistenEnProduccion(t *testing.T) {
	llave, err := tokens.GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	silencioso := slog.New(slog.NewTextHandler(io.Discard, nil))

	esperado := map[string]int{"dev": http.StatusOK, "test": http.StatusOK, "prod": http.StatusUnauthorized}
	for ambiente, estado := range esperado {
		t.Run(ambiente, func(t *testing.T) {
			almacen := memoria.Nueva()
			dep, err := armarDependencias(context.Background(), config.Configuracion{Ambiente: ambiente}, emisor, silencioso, almacen)
			if err != nil {
				t.Fatal(err)
			}
			manejador, _ := api.NuevoServidor(dep)
			for _, u := range memoria.UsuariosSeed {
				rec := httptest.NewRecorder()
				cuerpo := `{"correo":"` + u.Correo + `","contrasena":"` + u.Contrasena + `"}`
				req := httptest.NewRequest(http.MethodPost, "/api/sesiones", strings.NewReader(cuerpo))
				req.Header.Set("Content-Type", "application/json")
				manejador.ServeHTTP(rec, req)
				// La cuenta bloqueada del seed responde 403 en dev y test, pero también existe
				if ambiente != "prod" && u.Estado != service.EstadoActivo {
					continue
				}
				if rec.Code != estado {
					t.Fatalf("API_ENV=%s, login de %s: se esperaba %d, llegó %d", ambiente, u.Correo, estado, rec.Code)
				}
			}
			roles, err := almacen.ListarRoles(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if ambiente == "prod" && len(roles) != 0 {
				t.Fatalf("en prod no debía haber roles de prueba, hay %d", len(roles))
			}
		})
	}
}
