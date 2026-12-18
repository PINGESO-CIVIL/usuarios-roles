package memoria

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// Datos seed de desarrollo, documentados en docs/jwt-de-prueba.md
var (
	IDRolAdministrador = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	IDRolOperador      = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	IDRolUsuario       = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	// Roles que pidió el Gestor Documental para probar con login real
	IDRolLectorDocumentos   = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	IDRolOperadorDocumentos = uuid.MustParse("55555555-5555-4555-8555-555555555555")

	IDUsuarioAdmin    = uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	IDUsuarioOperador = uuid.MustParse("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	IDUsuarioUsuario  = uuid.MustParse("cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	// El mismo id y la misma contraseña que la cuenta bloqueada de los mocks del frontend
	IDUsuarioBloqueado = uuid.MustParse("dddddddd-dddd-4ddd-8ddd-dddddddddddd")

	IDUsuarioLectorDocumentos   = uuid.MustParse("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee")
	IDUsuarioOperadorDocumentos = uuid.MustParse("ffffffff-ffff-4fff-8fff-ffffffffffff")
)

// UsuarioSeed describe una cuenta de desarrollo con su contraseña en claro
// Rol en uuid.Nil deja la cuenta sin roles
type UsuarioSeed struct {
	ID         uuid.UUID
	Correo     string
	Contrasena string
	Rol        uuid.UUID
	Nombre     string
	Estado     service.EstadoUsuario
}

// UsuariosSeed son las cuentas de desarrollo
// bloqueado@dev.local sirve para ver el 403 de una cuenta bloqueada al iniciar sesión
var UsuariosSeed = []UsuarioSeed{
	{IDUsuarioAdmin, "admin@dev.local", "admin-dev-local", IDRolAdministrador, "Ada", service.EstadoActivo},
	{IDUsuarioOperador, "operador@dev.local", "operador-dev-local", IDRolOperador, "Olga", service.EstadoActivo},
	{IDUsuarioUsuario, "usuario@dev.local", "usuario-dev-local", IDRolUsuario, "Ulises", service.EstadoActivo},
	{IDUsuarioBloqueado, "bloqueado@dev.local", "bloqueado-dev-local", uuid.Nil, "Blanca", service.EstadoBloqueado},
	{IDUsuarioLectorDocumentos, "lector-documentos@dev.local", "lector-documentos-dev-local", IDRolLectorDocumentos, "Leo", service.EstadoActivo},
	{IDUsuarioOperadorDocumentos, "operador-documentos@dev.local", "operador-documentos-dev-local", IDRolOperadorDocumentos, "Dora", service.EstadoActivo},
}

// fechaSeed es fija para que las respuestas de los datos seed sean deterministas
var fechaSeed = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

// DestinoSeed es donde se cargan los datos de desarrollo: el store en memoria o el de PostgreSQL
type DestinoSeed interface {
	service.AlmacenUsuarios
	service.AlmacenRoles
	service.AlmacenPerfiles
}

// RolesSeed son los roles de desarrollo
func RolesSeed() []service.Rol {
	return []service.Rol{
		{
			ID: IDRolAdministrador, Nombre: service.RolAdministrador,
			Descripcion: "Administra usuarios, roles y perfiles",
			Permisos: []string{
				service.PermisoPerfilesOperar, service.PermisoProductosAdministrar, service.PermisoRolesAdministrar,
				service.PermisoUsuariosAdministrar,
			},
		},
		{
			ID: IDRolOperador, Nombre: "operador",
			Descripcion: "Opera los perfiles de los usuarios",
			Permisos:    []string{service.PermisoPerfilesOperar},
		},
		{
			ID: IDRolUsuario, Nombre: "usuario",
			Descripcion: "Usuario final: solo su propia sesión y su perfil",
			Permisos:    []string{},
		},
		{
			ID: IDRolLectorDocumentos, Nombre: "lector_documentos",
			Descripcion: "Lee documentos en el Gestor Documental",
			Permisos:    []string{"documentos:leer"},
		},
		{
			ID: IDRolOperadorDocumentos, Nombre: "operador_documentos",
			Descripcion: "Lee y carga documentos en el Gestor Documental",
			Permisos:    []string{"documentos:leer", "documentos:operar"},
		},
	}
}

// CargarSeed agrega los roles, usuarios y perfiles de desarrollo que falten, costoHash es
// el costo de bcrypt
// Revisa cada elemento por su id y crea solo lo que no existe: se puede llamar en cada
// arranque y también agrega lo nuevo a una base que ya tenía un seed anterior. Lo que ya
// existe no se toca, aunque alguien lo haya cambiado (por ejemplo, una contraseña)
func CargarSeed(ctx context.Context, m DestinoSeed, costoHash int) error {
	for _, r := range RolesSeed() {
		_, err := m.ObtenerRol(ctx, r.ID)
		if err == nil {
			continue
		}
		if !errors.Is(err, service.ErrNoEncontrado) {
			return fmt.Errorf("seed del rol %s: %w", r.Nombre, err)
		}
		r.CreadoEn, r.ActualizadoEn = fechaSeed, fechaSeed
		if err := m.CrearRol(ctx, r); err != nil {
			return fmt.Errorf("seed del rol %s: %w", r.Nombre, err)
		}
	}

	for _, s := range UsuariosSeed {
		if err := crearUsuarioSeed(ctx, m, s, costoHash); err != nil {
			return err
		}
		_, err := m.ObtenerPerfil(ctx, s.ID)
		if err == nil {
			continue
		}
		if !errors.Is(err, service.ErrNoEncontrado) {
			return fmt.Errorf("seed del perfil de %s: %w", s.Correo, err)
		}
		perfil := service.Perfil{
			UsuarioID: s.ID, Nombre: s.Nombre, Apellido: "Desarrollo",
			Atributos: map[string]any{}, ActualizadoEn: fechaSeed,
		}
		if err := m.GuardarPerfil(ctx, perfil); err != nil {
			return fmt.Errorf("seed del perfil de %s: %w", s.Correo, err)
		}
	}
	return nil
}

// crearUsuarioSeed crea la cuenta si no existe. El hash se calcula solo cuando hace falta,
// porque bcrypt con el costo de producción tarda
func crearUsuarioSeed(ctx context.Context, m DestinoSeed, s UsuarioSeed, costoHash int) error {
	_, err := m.ObtenerUsuario(ctx, s.ID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, service.ErrNoEncontrado) {
		return fmt.Errorf("seed de %s: %w", s.Correo, err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(s.Contrasena), costoHash)
	if err != nil {
		return fmt.Errorf("seed de %s: %w", s.Correo, err)
	}
	roles := []uuid.UUID{}
	if s.Rol != uuid.Nil {
		roles = []uuid.UUID{s.Rol}
	}
	u := service.Usuario{
		ID: s.ID, Correo: s.Correo, HashContrasena: hash, Estado: s.Estado,
		RolIDs: roles, CreadoEn: fechaSeed, ActualizadoEn: fechaSeed,
	}
	if err := m.CrearUsuario(ctx, u); err != nil {
		return fmt.Errorf("seed de %s: %w", s.Correo, err)
	}
	return nil
}
