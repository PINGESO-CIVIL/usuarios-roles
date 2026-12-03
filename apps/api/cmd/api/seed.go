package main

import (
	"context"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/postgres"
)

// cargarSeed carga los datos de desarrollo. Con PostgreSQL va en una sola transacción: si
// falla a medias no queda nada, y el próximo arranque lo vuelve a intentar completo
func cargarSeed(ctx context.Context, almacen memoria.DestinoSeed, costoHash int) error {
	if pg, ok := almacen.(*postgres.Postgres); ok {
		return pg.EnTransaccion(ctx, func(tx *postgres.Postgres) error {
			return memoria.CargarSeed(ctx, tx, costoHash)
		})
	}
	return memoria.CargarSeed(ctx, almacen, costoHash)
}
