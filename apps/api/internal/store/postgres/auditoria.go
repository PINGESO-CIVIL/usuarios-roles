package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// registrarEvento guarda el evento de auditoría del contexto, si lo hay
// Se llama dentro de la transacción del cambio, así se guardan los dos o ninguno
func registrarEvento(ctx context.Context, q *repository.Queries) error {
	ev, ok := service.EventoDe(ctx)
	if !ok {
		return nil
	}
	detalle, err := json.Marshal(ev.Detalle)
	if err != nil {
		return fmt.Errorf("detalle de auditoría inválido: %w", err)
	}
	return q.RegistrarAuditoria(ctx, repository.RegistrarAuditoriaParams{
		ActorID:   idOpcional(ev.ActorID),
		Accion:    ev.Accion,
		Recurso:   ev.Recurso,
		RecursoID: idOpcional(ev.RecursoID),
		Detalle:   detalle,
	})
}

// ListarAuditoria devuelve los registros de un recurso, del más antiguo al más nuevo
func (p *Postgres) ListarAuditoria(ctx context.Context, recurso string, recursoID uuid.UUID) ([]service.RegistroAuditoria, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	filas, err := p.q.ListarAuditoriaDeRecurso(ctx, repository.ListarAuditoriaDeRecursoParams{
		Recurso: recurso, RecursoID: &recursoID,
	})
	if err != nil {
		return nil, traducir(err)
	}
	registros := make([]service.RegistroAuditoria, 0, len(filas))
	for _, f := range filas {
		r := service.RegistroAuditoria{
			ID:         f.ID,
			OcurridoEn: f.OcurridoEn,
			Evento:     service.Evento{Accion: f.Accion, Recurso: f.Recurso, Detalle: map[string]any{}},
		}
		if f.ActorID != nil {
			r.ActorID = *f.ActorID
		}
		if f.RecursoID != nil {
			r.RecursoID = *f.RecursoID
		}
		if err := json.Unmarshal(f.Detalle, &r.Detalle); err != nil {
			return nil, fmt.Errorf("detalle de auditoría ilegible: %w", err)
		}
		registros = append(registros, r)
	}
	return registros, nil
}

// idOpcional deja NULL en la base cuando no hay ID
func idOpcional(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}
