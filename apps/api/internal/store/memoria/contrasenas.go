package memoria

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// CambiarContrasena cambia solo el hash de la contraseña y la fecha de actualización
func (m *Memoria) CambiarContrasena(ctx context.Context, id uuid.UUID, hash []byte, cuando time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, existe := m.usuarios[id]
	if !existe {
		return service.ErrNoEncontrado
	}
	u.HashContrasena = slices.Clone(hash)
	u.ActualizadoEn = cuando
	m.usuarios[id] = u
	m.registrar(ctx)
	return nil
}
