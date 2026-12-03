package service

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Interfaces de almacenamiento que consume el service
// Si el registro no existe se devuelve ErrNoEncontrado, y si choca
// con una restricción de unicidad (correo o nombre de rol) se devuelve ErrConflicto
// (en PostgreSQL, ErrCorreoOcupado o ErrNombreRolOcupado). Un rol inexistente al asignarlo
// da ErrRolInexistente, borrar un rol asignado da ErrRolAsignado y un valor que la base
// rechaza (CHECK o byte nulo) da ErrDatoInvalido
// Los métodos devuelven copias, modificar lo recibido no altera lo guardado

// AlmacenUsuarios guarda las cuentas
type AlmacenUsuarios interface {
	ObtenerUsuario(ctx context.Context, id uuid.UUID) (Usuario, error)
	// BuscarUsuarioPorCorreo no distingue mayúsculas
	BuscarUsuarioPorCorreo(ctx context.Context, correo string) (Usuario, error)
	// ListarUsuarios devuelve la página pedida, ordenada por fecha de creación, y el total
	ListarUsuarios(ctx context.Context, filtro FiltroUsuarios) ([]Usuario, int, error)
	// CrearUsuario rechaza con ErrConflicto un correo repetido sin distinguir mayúsculas
	CrearUsuario(ctx context.Context, u Usuario) error
	// ActualizarUsuario reemplaza el correo, el estado, la fecha de actualización y los roles
	// No toca la contraseña ni el último acceso, que cambian CambiarContrasena y RegistrarAcceso
	// Rechaza con ErrSinAdministradores el cambio que deja al sistema sin administradores activos
	// La revisión y el guardado son atómicos, dos cambios simultáneos no pueden dejarlo en cero
	ActualizarUsuario(ctx context.Context, u Usuario) error
	// RegistrarAcceso cambia solo el último acceso del usuario
	RegistrarAcceso(ctx context.Context, id uuid.UUID, cuando time.Time) error
	// CambiarContrasena cambia solo el hash de la contraseña y la fecha de actualización
	CambiarContrasena(ctx context.Context, id uuid.UUID, hash []byte, cuando time.Time) error
	ContarUsuariosConRol(ctx context.Context, rolID uuid.UUID) (int, error)
	ContarUsuariosActivosConRol(ctx context.Context, rolID uuid.UUID) (int, error)
}

// AlmacenRoles guarda los roles
type AlmacenRoles interface {
	ListarRoles(ctx context.Context) ([]Rol, error)
	ObtenerRol(ctx context.Context, id uuid.UUID) (Rol, error)
	BuscarRolPorNombre(ctx context.Context, nombre string) (Rol, error)
	CrearRol(ctx context.Context, r Rol) error
	ActualizarRol(ctx context.Context, r Rol) error
	EliminarRol(ctx context.Context, id uuid.UUID) error
}

// AlmacenAuditoria lee los cambios registrados
// Los stores guardan cada cambio con el evento del contexto (EventoDe) dentro de la misma
// transacción del método de escritura
type AlmacenAuditoria interface {
	// ListarAuditoria devuelve los registros de un recurso, del más antiguo al más nuevo
	ListarAuditoria(ctx context.Context, recurso string, recursoID uuid.UUID) ([]RegistroAuditoria, error)
}

// AlmacenPerfiles guarda un perfil por usuario
type AlmacenPerfiles interface {
	ObtenerPerfil(ctx context.Context, usuarioID uuid.UUID) (Perfil, error)
	GuardarPerfil(ctx context.Context, p Perfil) error
}
