package memoria

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

func TestCambiarContrasena(t *testing.T) {
	m := conSeed(t)
	ctx := context.Background()
	antes, err := m.ObtenerUsuario(ctx, IDUsuarioUsuario)
	if err != nil {
		t.Fatal(err)
	}
	cuando := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	hash := []byte("hash-nuevo")
	if err := m.CambiarContrasena(ctx, IDUsuarioUsuario, hash, cuando); err != nil {
		t.Fatal(err)
	}
	hash[0] = 'X' // el almacén guarda su propia copia

	u, _ := m.ObtenerUsuario(ctx, IDUsuarioUsuario)
	if string(u.HashContrasena) != "hash-nuevo" || !u.ActualizadoEn.Equal(cuando) {
		t.Fatalf("se esperaba el hash nuevo y la fecha %v: %q %v", cuando, u.HashContrasena, u.ActualizadoEn)
	}
	if u.Estado != antes.Estado || u.Correo != antes.Correo || len(u.RolIDs) != len(antes.RolIDs) {
		t.Fatalf("solo debían cambiar el hash y la fecha: %+v", u)
	}
	if err := m.CambiarContrasena(ctx, uuid.New(), hash, cuando); !errors.Is(err, service.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado, llegó %v", err)
	}
}
