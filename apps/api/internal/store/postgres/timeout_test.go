package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

func TestStoreConfiguraPlazoDeCincoSegundos(t *testing.T) {
	s := Nuevo(nil)
	if s.plazoConsulta() != 5*time.Second {
		t.Fatalf("plazoConsulta() = %v, se esperaba 5s", s.plazoConsulta())
	}
}

// Simula una consulta bloqueada en PostgreSQL (MF-04) y verifica que el store la
// cancela al vencer su plazo sin dejar la llamada colgada
func TestConsultaBloqueadaVencePorTimeout(t *testing.T) {
	s := nuevoStore(t)
	s.plazo = 150 * time.Millisecond

	pool, ok := s.conexion.(*pgxpool.Pool)
	if !ok {
		t.Fatal("se esperaba *pgxpool.Pool en s.conexion")
	}

	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	sinError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })

	_, err = tx.Exec(ctx, "LOCK TABLE usuarios IN ACCESS EXCLUSIVE MODE")
	sinError(t, err)

	inicio := time.Now()
	_, _, err = s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 1, Limite: 10})
	duracion := time.Since(inicio)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("se esperaba context.DeadlineExceeded, llegó: %v", err)
	}
	if duracion >= time.Second {
		t.Fatalf("la consulta bloqueada tardó demasiado: %v", duracion)
	}

	// Al liberar el bloqueo, las consultas siguientes vuelven a funcionar
	sinError(t, tx.Rollback(ctx))
	_, _, err = s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 1, Limite: 10})
	sinError(t, err)
}
