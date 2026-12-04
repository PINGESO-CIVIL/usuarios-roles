package e2e

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Verifica MF-04 contra el binario real y PostgreSQL: una consulta bloqueada vence
// por el timeout de 5 s y responde error RFC 9457 sin dejar la petición colgada
func TestConsultaBloqueadaRespondeAntesDeColgarse(t *testing.T) {
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	alta := admin.llamar(t, http.MethodPost, "/api/usuarios", map[string]any{
		"correo":     "bloqueado-mf04@ejemplo.cl",
		"contrasena": "clave-bloqueado-mf04",
	})
	esperar(t, alta, http.StatusCreated)
	creado := leer[usuario](t, alta)

	ctx := context.Background()
	conexion, err := pgx.Connect(ctx, urlBaseE2E)
	if err != nil {
		t.Fatalf("no se pudo conectar a la base e2e: %v", err)
	}
	defer conexion.Close(ctx)

	tx, err := conexion.Begin(ctx)
	if err != nil {
		t.Fatalf("no se pudo iniciar la transacción de bloqueo: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })

	// Bloquea la fila del usuario recién creado para que PATCH /api/usuarios/{id} quede esperando
	var bloqueado string
	if err := tx.QueryRow(ctx, "SELECT id::text FROM usuarios WHERE id = $1 FOR UPDATE", creado.ID).Scan(&bloqueado); err != nil {
		t.Fatalf("no se pudo bloquear la fila del usuario: %v", err)
	}

	inicio := time.Now()
	resp, err := admin.hacer(http.MethodPatch, "/api/usuarios/"+creado.ID, map[string]any{
		"correo": "bloqueado-mf04-nuevo@ejemplo.cl",
	})
	duracion := time.Since(inicio)
	if err != nil {
		t.Fatalf("el cliente HTTP falló en lugar de recibir la respuesta de error: %v (tardó %v)", err, duracion)
	}

	esperar(t, resp, http.StatusInternalServerError)
	if strings.Contains(string(resp.cuerpo), "usuarios") || strings.Contains(string(resp.cuerpo), "SQL") {
		t.Fatalf("el error no debe exponer detalles internos: %s", resp.cuerpo)
	}
	if duracion < 4*time.Second || duracion >= 10*time.Second {
		t.Fatalf("la API debía responder alrededor del timeout de 5 s, tardó %v", duracion)
	}

	// Al liberar el bloqueo, el servicio sigue atendiendo normalmente
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("no se pudo liberar el bloqueo: %v", err)
	}
	esperar(t, admin.llamar(t, http.MethodGet, "/api/usuarios/"+creado.ID, nil), http.StatusOK)
}
