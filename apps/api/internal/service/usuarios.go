package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Usuarios administra las cuentas y sus roles
type Usuarios struct {
	usuarios  AlmacenUsuarios
	roles     AlmacenRoles
	costoHash int
	ahora     Reloj
}

// NuevoUsuarios arma el service, costoHash es el costo de bcrypt
func NuevoUsuarios(usuarios AlmacenUsuarios, roles AlmacenRoles, costoHash int, ahora Reloj) *Usuarios {
	return &Usuarios{usuarios: usuarios, roles: roles, costoHash: costoHash, ahora: ahora}
}

const mensajeUsuarioNoExiste = "El usuario no existe"

// Listar devuelve una página de usuarios
func (s *Usuarios) Listar(ctx context.Context, f FiltroUsuarios) (PaginaUsuarios, error) {
	if f.Estado != "" && !f.Estado.Valido() {
		return PaginaUsuarios{}, nuevoError(ErrValidacion, "Estado desconocido")
	}
	lista, total, err := s.usuarios.ListarUsuarios(ctx, f)
	if err != nil {
		return PaginaUsuarios{}, err
	}
	datos := make([]UsuarioDetalle, 0, len(lista))
	for _, u := range lista {
		d, _, err := detalle(ctx, s.roles, u)
		if err != nil {
			return PaginaUsuarios{}, err
		}
		datos = append(datos, d)
	}
	return PaginaUsuarios{Datos: datos, Total: total}, nil
}

// Obtener devuelve un usuario
func (s *Usuarios) Obtener(ctx context.Context, id uuid.UUID) (UsuarioDetalle, error) {
	u, err := s.usuarios.ObtenerUsuario(ctx, id)
	if err != nil {
		return UsuarioDetalle{}, noEncontrado(err, mensajeUsuarioNoExiste)
	}
	d, _, err := detalle(ctx, s.roles, u)
	return d, err
}

// NuevoUsuario son los datos para crear una cuenta
type NuevoUsuario struct {
	Correo     string
	Contrasena string
	RolIDs     []uuid.UUID
}

// Crear registra una cuenta activa, el correo es único sin distinguir mayúsculas
func (s *Usuarios) Crear(ctx context.Context, n NuevoUsuario) (UsuarioDetalle, error) {
	if err := validarContrasenaNueva(n.Contrasena); err != nil {
		return UsuarioDetalle{}, err
	}
	rolIDs, err := verificarRolesExisten(ctx, s.roles, n.RolIDs)
	if err != nil {
		return UsuarioDetalle{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(n.Contrasena), s.costoHash)
	if err != nil {
		return UsuarioDetalle{}, fmt.Errorf("no se pudo calcular el hash: %w", err)
	}
	ahora := s.ahora()
	u := Usuario{
		ID: uuid.New(), Correo: normalizarCorreo(n.Correo), HashContrasena: hash,
		Estado: EstadoActivo, RolIDs: rolIDs, CreadoEn: ahora, ActualizadoEn: ahora,
	}
	ctx = ConEvento(ctx, AccionCrear, RecursoUsuario, u.ID, map[string]any{
		"correo": u.Correo, "estado": u.Estado, "roles": u.RolIDs,
	})
	if err := s.usuarios.CrearUsuario(ctx, u); err != nil {
		return UsuarioDetalle{}, conflictoDeCorreo(err)
	}
	d, _, err := detalle(ctx, s.roles, u)
	return d, err
}

// CambiosUsuario son los campos editables, los nil no se tocan
type CambiosUsuario struct {
	Correo *string
	Estado *EstadoUsuario
}

// Actualizar cambia el correo o el estado
func (s *Usuarios) Actualizar(ctx context.Context, id uuid.UUID, c CambiosUsuario) (UsuarioDetalle, error) {
	if c.Correo == nil && c.Estado == nil {
		return UsuarioDetalle{}, nuevoError(ErrValidacion, "Indica al menos un campo para cambiar")
	}
	if c.Estado != nil && !c.Estado.Valido() {
		return UsuarioDetalle{}, nuevoError(ErrValidacion, "Estado desconocido")
	}
	u, err := s.usuarios.ObtenerUsuario(ctx, id)
	if err != nil {
		return UsuarioDetalle{}, noEncontrado(err, mensajeUsuarioNoExiste)
	}
	// Solo quedan en la auditoría los campos pedidos, con su valor anterior y el nuevo
	cambios := map[string]any{}
	if c.Correo != nil {
		nuevo := normalizarCorreo(*c.Correo)
		cambios["correo"] = map[string]any{"antes": u.Correo, "despues": nuevo}
		u.Correo = nuevo
	}
	if c.Estado != nil {
		cambios["estado"] = map[string]any{"antes": u.Estado, "despues": *c.Estado}
		u.Estado = *c.Estado
	}
	ctx = ConEvento(ctx, AccionActualizar, RecursoUsuario, u.ID, cambios)
	if err := s.guardar(ctx, &u); err != nil {
		return UsuarioDetalle{}, err
	}
	d, _, err := detalle(ctx, s.roles, u)
	return d, err
}

// Desactivar deja la cuenta como inactiva, no borra datos
func (s *Usuarios) Desactivar(ctx context.Context, id uuid.UUID) error {
	u, err := s.usuarios.ObtenerUsuario(ctx, id)
	if err != nil {
		return noEncontrado(err, mensajeUsuarioNoExiste)
	}
	ctx = ConEvento(ctx, AccionDesactivar, RecursoUsuario, u.ID, map[string]any{"estado_anterior": u.Estado})
	u.Estado = EstadoInactivo
	return s.guardar(ctx, &u)
}

// Roles devuelve los roles asignados
func (s *Usuarios) Roles(ctx context.Context, id uuid.UUID) ([]RolResumen, error) {
	d, err := s.Obtener(ctx, id)
	if err != nil {
		return nil, err
	}
	return d.Roles, nil
}

// AsignarRoles reemplaza la lista completa de roles del usuario
func (s *Usuarios) AsignarRoles(ctx context.Context, id uuid.UUID, rolIDs []uuid.UUID) ([]RolResumen, error) {
	u, err := s.usuarios.ObtenerUsuario(ctx, id)
	if err != nil {
		return nil, noEncontrado(err, mensajeUsuarioNoExiste)
	}
	ids, err := verificarRolesExisten(ctx, s.roles, rolIDs)
	if err != nil {
		return nil, err
	}
	ctx = ConEvento(ctx, AccionAsignarRoles, RecursoUsuario, u.ID, map[string]any{
		"antes": u.RolIDs, "despues": ids,
	})
	u.RolIDs = ids
	if err := s.guardar(ctx, &u); err != nil {
		return nil, err
	}
	d, _, err := detalle(ctx, s.roles, u)
	if err != nil {
		return nil, err
	}
	return d.Roles, nil
}

// guardar fija ActualizadoEn en u y persiste el cambio
// La regla del último administrador la revisa el store en la misma transacción del guardado
func (s *Usuarios) guardar(ctx context.Context, u *Usuario) error {
	u.ActualizadoEn = s.ahora()
	err := s.usuarios.ActualizarUsuario(ctx, *u)
	if errors.Is(err, ErrSinAdministradores) {
		return nuevoError(ErrConflicto, "Debe quedar al menos un administrador activo")
	}
	if err != nil {
		return conflictoDeCorreo(noEncontrado(err, mensajeUsuarioNoExiste))
	}
	return nil
}

func conflictoDeCorreo(err error) error {
	var negocio *ErrorNegocio
	if errors.Is(err, ErrConflicto) && !errors.As(err, &negocio) {
		return nuevoError(ErrConflicto, "Ya existe un usuario con ese correo")
	}
	return err
}
