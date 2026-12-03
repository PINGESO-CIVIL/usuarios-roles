package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/config"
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

// ejecutarSeed es el subcomando seed (servicio seed del perfil dev de Docker Compose): carga
// en PostgreSQL los datos de desarrollo que falten y termina. Se puede correr aunque la API
// ya los haya cargado al arrancar
func ejecutarSeed(ctx context.Context, salida io.Writer) error {
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}
	if cfg.EsProduccion() {
		return errors.New("el seed de desarrollo no se carga con API_ENV=prod")
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL inválida: %w", err)
	}
	defer pool.Close()
	if err := cargarSeed(ctx, postgres.Nuevo(pool), bcrypt.DefaultCost); err != nil {
		return fmt.Errorf("no se pudo cargar el seed: %w", err)
	}
	_, err = fmt.Fprintf(salida, "seed de desarrollo listo: %d roles y %d usuarios\n",
		len(memoria.RolesSeed()), len(memoria.UsuariosSeed))
	return err
}
