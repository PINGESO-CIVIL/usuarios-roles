package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Roles administra los roles y el catálogo de permisos
type Roles struct {
	roles    AlmacenRoles
	usuarios AlmacenUsuarios
	ahora    Reloj
}

// NuevoRoles arma el service
func NuevoRoles(roles AlmacenRoles, usuarios AlmacenUsuarios, ahora Reloj) *Roles {
	return &Roles{roles: roles, usuarios: usuarios, ahora: ahora}
}

const (
	mensajeRolNoExiste   = "El rol no existe"
	mensajeRolProtegido  = "El rol administrador está protegido: no se modifica ni se elimina"
	mensajeNombreOcupado = "Ya existe un rol con ese nombre"
	mensajeRolAsignado   = "El rol está asignado a usuarios: quítalo de ellos antes de eliminarlo"
)

// Listar devuelve todos los roles
func (s *Roles) Listar(ctx context.Context) ([]Rol, error) {
	return s.roles.ListarRoles(ctx)
}

// Obtener devuelve un rol
func (s *Roles) Obtener(ctx context.Context, id uuid.UUID) (Rol, error) {
	r, err := s.roles.ObtenerRol(ctx, id)
	return r, noEncontrado(err, mensajeRolNoExiste)
}

// NuevoRol son los datos para crear un rol, los permisos pueden ser de cualquier
// servicio, siempre que cumplan el formato <recurso>:<accion>
type NuevoRol struct {
	Nombre      string
	Descripcion string
	Permisos    []string
}

// Crear registra un rol con nombre único
func (s *Roles) Crear(ctx context.Context, n NuevoRol) (Rol, error) {
	permisos, err := normalizarPermisos(n.Permisos)
	if err != nil {
		return Rol{}, err
	}
	ahora := s.ahora()
	r := Rol{
		ID: uuid.New(), Nombre: n.Nombre, Descripcion: n.Descripcion, Permisos: permisos,
		CreadoEn: ahora, ActualizadoEn: ahora,
	}
	ctx = ConEvento(ctx, AccionCrear, RecursoRol, r.ID, map[string]any{"nombre": r.Nombre, "permisos": r.Permisos})
	if err := s.roles.CrearRol(ctx, r); err != nil {
		if errors.Is(err, ErrConflicto) {
			return Rol{}, nuevoError(ErrConflicto, mensajeNombreOcupado)
		}
		return Rol{}, err
	}
	return r, nil
}

// CambiosRol son los campos editables, los nil no se tocan
type CambiosRol struct {
	Descripcion *string
	Permisos    *[]string
}

// Actualizar cambia la descripción o los permisos, el rol administrador no se modifica,
// para que nadie le quite permisos y deje el sistema sin administración
func (s *Roles) Actualizar(ctx context.Context, id uuid.UUID, c CambiosRol) (Rol, error) {
	if c.Descripcion == nil && c.Permisos == nil {
		return Rol{}, nuevoError(ErrValidacion, "Indica al menos un campo para cambiar")
	}
	r, err := s.roles.ObtenerRol(ctx, id)
	if err != nil {
		return Rol{}, noEncontrado(err, mensajeRolNoExiste)
	}
	if r.Nombre == RolAdministrador {
		return Rol{}, nuevoError(ErrConflicto, mensajeRolProtegido)
	}
	cambios := map[string]any{}
	if c.Descripcion != nil {
		cambios["descripcion"] = map[string]any{"antes": r.Descripcion, "despues": *c.Descripcion}
		r.Descripcion = *c.Descripcion
	}
	if c.Permisos != nil {
		permisos, err := normalizarPermisos(*c.Permisos)
		if err != nil {
			return Rol{}, err
		}
		cambios["permisos"] = map[string]any{"antes": r.Permisos, "despues": permisos}
		r.Permisos = permisos
	}
	r.ActualizadoEn = s.ahora()
	ctx = ConEvento(ctx, AccionActualizar, RecursoRol, r.ID, cambios)
	if err := s.roles.ActualizarRol(ctx, r); err != nil {
		return Rol{}, noEncontrado(err, mensajeRolNoExiste)
	}
	return r, nil
}

// Eliminar borra un rol que nadie tiene asignado
func (s *Roles) Eliminar(ctx context.Context, id uuid.UUID) error {
	r, err := s.roles.ObtenerRol(ctx, id)
	if err != nil {
		return noEncontrado(err, mensajeRolNoExiste)
	}
	if r.Nombre == RolAdministrador {
		return nuevoError(ErrConflicto, mensajeRolProtegido)
	}
	asignados, err := s.usuarios.ContarUsuariosConRol(ctx, id)
	if err != nil {
		return err
	}
	if asignados > 0 {
		return nuevoError(ErrConflicto, mensajeRolAsignado)
	}
	// Si alguien asigna el rol entre la cuenta y el borrado, la base lo rechaza y el store
	// devuelve ErrRolAsignado
	ctx = ConEvento(ctx, AccionEliminar, RecursoRol, id, map[string]any{"nombre": r.Nombre, "permisos": r.Permisos})
	return noEncontrado(s.roles.EliminarRol(ctx, id), mensajeRolNoExiste)
}

// Permisos devuelve el catálogo de permisos propios del servicio
func (s *Roles) Permisos(_ context.Context) []Permiso {
	return CatalogoPermisos()
}
