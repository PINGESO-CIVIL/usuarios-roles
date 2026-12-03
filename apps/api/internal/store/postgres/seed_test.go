package postgres

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// cargarSeedEnTransaccion carga el seed como lo hacen la API y el subcomando seed
func cargarSeedEnTransaccion(t *testing.T, s *Postgres) {
	t.Helper()
	sinError(t, s.EnTransaccion(context.Background(), func(tx *Postgres) error {
		return memoria.CargarSeed(context.Background(), tx, bcrypt.MinCost)
	}))
}

// contarSeed devuelve cuántos usuarios, roles y perfiles hay en la base
func contarSeed(t *testing.T, s *Postgres) (usuarios, roles, perfiles int) {
	t.Helper()
	ctx := context.Background()
	_, usuarios, err := s.ListarUsuarios(ctx, service.FiltroUsuarios{Pagina: 1, Limite: 100})
	sinError(t, err)
	lista, err := s.ListarRoles(ctx)
	sinError(t, err)
	for _, u := range memoria.UsuariosSeed {
		if _, err := s.ObtenerPerfil(ctx, u.ID); err == nil {
			perfiles++
		}
	}
	return usuarios, len(lista), perfiles
}

func TestSeedDosVecesNoDuplicaNada(t *testing.T) {
	s := nuevoStore(t)
	cargarSeedEnTransaccion(t, s)
	u1, r1, p1 := contarSeed(t, s)
	cargarSeedEnTransaccion(t, s)
	u2, r2, p2 := contarSeed(t, s)

	if u1 != len(memoria.UsuariosSeed) || r1 != len(memoria.RolesSeed()) || p1 != len(memoria.UsuariosSeed) {
		t.Fatalf("primera carga incompleta: %d usuarios, %d roles, %d perfiles", u1, r1, p1)
	}
	if u2 != u1 || r2 != r1 || p2 != p1 {
		t.Fatalf("la segunda carga duplicó datos: %d/%d usuarios, %d/%d roles, %d/%d perfiles", u1, u2, r1, r2, p1, p2)
	}
}

// Una base con el seed anterior (sin bloqueado@dev.local) recibe solo la cuenta nueva y su
// perfil. Lo que ya existía no se toca, aunque se haya cambiado
func TestSeedAgregaBloqueadoAUnaBaseConElSeedAnterior(t *testing.T) {
	s := nuevoStore(t)
	ctx := context.Background()
	completo := memoria.UsuariosSeed
	memoria.UsuariosSeed = completo[:3]
	cargarSeedEnTransaccion(t, s)
	memoria.UsuariosSeed = completo
	if _, err := s.ObtenerUsuario(ctx, memoria.IDUsuarioBloqueado); err == nil {
		t.Fatal("el seed anterior no debía tener la cuenta bloqueada")
	}
	// Alguien cambió la contraseña del administrador: el seed no debe volver a la de fábrica
	otra, err := bcrypt.GenerateFromPassword([]byte("una-clave-propia"), bcrypt.MinCost)
	sinError(t, err)
	sinError(t, s.CambiarContrasena(ctx, memoria.IDUsuarioAdmin, otra, ahora))

	cargarSeedEnTransaccion(t, s)

	b, err := s.ObtenerUsuario(ctx, memoria.IDUsuarioBloqueado)
	sinError(t, err)
	if b.Correo != "bloqueado@dev.local" || b.Estado != service.EstadoBloqueado || len(b.RolIDs) != 0 {
		t.Fatalf("cuenta bloqueada inesperada: %+v", b)
	}
	if bcrypt.CompareHashAndPassword(b.HashContrasena, []byte("bloqueado-dev-local")) != nil {
		t.Fatal("la contraseña de bloqueado@dev.local no es la documentada")
	}
	if _, err := s.ObtenerPerfil(ctx, memoria.IDUsuarioBloqueado); err != nil {
		t.Fatalf("debía crear el perfil de la cuenta bloqueada: %v", err)
	}
	admin, err := s.ObtenerUsuario(ctx, memoria.IDUsuarioAdmin)
	sinError(t, err)
	if bcrypt.CompareHashAndPassword(admin.HashContrasena, []byte("una-clave-propia")) != nil {
		t.Fatal("el seed no debía cambiar la contraseña del administrador")
	}
	if u, r, p := contarSeed(t, s); u != len(memoria.UsuariosSeed) || r != len(memoria.RolesSeed()) || p != len(memoria.UsuariosSeed) {
		t.Fatalf("se esperaba el seed completo sin duplicados: %d usuarios, %d roles, %d perfiles", u, r, p)
	}
}
