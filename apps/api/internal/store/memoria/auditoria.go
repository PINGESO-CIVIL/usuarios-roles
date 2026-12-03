package memoria

import (
	"context"
	"maps"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// registrar guarda el evento de auditoría del contexto, si lo hay
// Se llama con el candado tomado y solo cuando el cambio ya se aplicó
func (m *Memoria) registrar(ctx context.Context) {
	ev, ok := service.EventoDe(ctx)
	if !ok {
		return
	}
	ev.Detalle = maps.Clone(ev.Detalle)
	m.auditoria = append(m.auditoria, service.RegistroAuditoria{
		Evento:     ev,
		ID:         int64(len(m.auditoria) + 1),
		OcurridoEn: time.Now(),
	})
}

// ListarAuditoria devuelve los registros de un recurso, del más antiguo al más nuevo
func (m *Memoria) ListarAuditoria(_ context.Context, recurso string, recursoID uuid.UUID) ([]service.RegistroAuditoria, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	registros := []service.RegistroAuditoria{}
	for _, r := range m.auditoria {
		if r.Recurso == recurso && r.RecursoID == recursoID {
			r.Detalle = maps.Clone(r.Detalle)
			registros = append(registros, r)
		}
	}
	return registros, nil
}
