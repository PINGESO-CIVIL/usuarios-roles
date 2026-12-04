package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

type bdLenta struct{}

func (bdLenta) Ping(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

type usuariosLentos struct {
	ServicioUsuarios
	plazo time.Duration
}

func (u usuariosLentos) Listar(ctx context.Context, _ service.FiltroUsuarios) (service.PaginaUsuarios, error) {
	ctxLento, cancelar := context.WithTimeout(ctx, u.plazo)
	defer cancelar()
	<-ctxLento.Done()
	return service.PaginaUsuarios{}, ctxLento.Err()
}

func TestReadyzConBaseLentaResponde503(t *testing.T) {
	servidor, _ := NuevoServidor(Dependencias{BD: bdLenta{}})
	ctx, cancelar := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelar()

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	inicio := time.Now()
	servidor.ServeHTTP(rec, req)

	if time.Since(inicio) >= time.Second {
		t.Fatalf("/readyz tardó demasiado: %v", time.Since(inicio))
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("se esperaba 503, llegó %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Fatalf("el error debe ser problem+json, llegó %q", rec.Header().Get("Content-Type"))
	}
}

func TestConsultaLentaResponde500SinDetalles(t *testing.T) {
	llave, err := tokens.GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	m := memoria.Nueva()
	if err := memoria.CargarSeed(context.Background(), m, bcrypt.MinCost); err != nil {
		t.Fatal(err)
	}
	emisor := tokens.NuevoEmisor(llave, emisorPruebas, audienciaPruebas, 15*time.Minute)
	sesiones, err := service.NuevoSesiones(m, m, emisor, bcrypt.MinCost, time.Now)
	if err != nil {
		t.Fatal(err)
	}

	handler, _ := NuevoServidor(Dependencias{
		Sesiones: sesiones,
		Usuarios: usuariosLentos{
			ServicioUsuarios: service.NuevoUsuarios(m, m, bcrypt.MinCost, time.Now),
			plazo:            50 * time.Millisecond,
		},
		Roles:    service.NuevoRoles(m, m, time.Now),
		Perfiles: service.NuevoPerfiles(m, m, time.Now),
	})

	token, _, err := emisor.Emitir(memoria.IDUsuarioAdmin.String(), []string{"administrador"}, []string{"usuarios:administrar"})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/usuarios", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	inicio := time.Now()
	handler.ServeHTTP(rec, req)

	if time.Since(inicio) >= time.Second {
		t.Fatalf("la petición tardó demasiado: %v", time.Since(inicio))
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("se esperaba 500, llegó %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("el error debe ser problem+json, llegó %q", rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "Error interno del servidor") || strings.Contains(rec.Body.String(), "deadline") {
		t.Fatalf("el cuerpo no debe exponer detalles del timeout: %s", rec.Body.String())
	}
}
