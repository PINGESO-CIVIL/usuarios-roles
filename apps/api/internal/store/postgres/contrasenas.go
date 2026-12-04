package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// CambiarContrasena cambia solo el hash de la contraseña y la fecha de actualización,
// así no pisa un bloqueo u otro cambio del usuario que ocurra al mismo tiempo
func (p *Postgres) CambiarContrasena(ctx context.Context, id uuid.UUID, hash []byte, cuando time.Time) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		filas, err := q.CambiarContrasena(ctx, repository.CambiarContrasenaParams{
			ID: id, HashContrasena: string(hash), ActualizadoEn: cuando,
		})
		if err == nil && filas == 0 {
			return service.ErrNoEncontrado
		}
		return err
	}))
}
