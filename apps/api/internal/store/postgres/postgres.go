// Paquete postgres implementa los puertos de almacenamiento del service con PostgreSQL
// Usa las consultas generadas por sqlc en internal/repository y no tiene reglas de negocio
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// tiempoMaximoConsulta acota cada llamada a la base para que una consulta lenta
// o bloqueada no deje la petición colgada (MF-04)
const tiempoMaximoConsulta = 5 * time.Second

// Postgres guarda usuarios, roles y perfiles en la base del servicio
type Postgres struct {
	// conexion es el pool o, dentro de EnTransaccion, la transacción en curso: las
	// transacciones de cada método pasan a ser savepoints de la de afuera
	conexion iniciador
	q        *repository.Queries
	plazo    time.Duration
}

// iniciador abre una transacción, lo cumplen *pgxpool.Pool y pgx.Tx
type iniciador interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Comprobación en compilación de que Postgres cumple los puertos
var (
	_ service.AlmacenUsuarios  = (*Postgres)(nil)
	_ service.AlmacenRoles     = (*Postgres)(nil)
	_ service.AlmacenPerfiles  = (*Postgres)(nil)
	_ service.AlmacenAuditoria = (*Postgres)(nil)
)

// Nuevo arma el store sobre un pool de conexiones ya creado
func Nuevo(pool *pgxpool.Pool) *Postgres {
	return &Postgres{conexion: pool, q: repository.New(pool), plazo: tiempoMaximoConsulta}
}

func (p *Postgres) plazoConsulta() time.Duration {
	if p.plazo > 0 {
		return p.plazo
	}
	return tiempoMaximoConsulta
}

func (p *Postgres) conPlazo(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, p.plazoConsulta())
}

// EnTransaccion ejecuta fn con un store cuyas operaciones van todas en una misma
// transacción: si fn falla, no queda nada de lo que hizo. Lo usa el seed
func (p *Postgres) EnTransaccion(ctx context.Context, fn func(tx *Postgres) error) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return pgx.BeginFunc(ctx, p.conexion, func(tx pgx.Tx) error {
		return fn(&Postgres{conexion: tx, q: p.q.WithTx(tx), plazo: p.plazo})
	})
}

// Códigos de error de PostgreSQL que se traducen a errores del service
const (
	codigoUnico          = "23505" // unique_violation
	codigoReferencia     = "23503" // foreign_key_violation
	codigoCheck          = "23514" // check_violation
	codigoByteInvalido   = "22021" // character_not_in_repertoire, por ejemplo un byte nulo en text
	codigoNoTraducible   = "22P05" // untranslatable_character, por ejemplo el carácter nulo en jsonb
	constraintCorreo     = "usuarios_correo_unico"
	constraintNombreRol  = "roles_nombre_key"
	constraintRolUsuario = "usuario_roles_rol_id_fkey"
)

// traducir convierte los errores de la base en los errores que entiende el service
func traducir(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return service.ErrNoEncontrado
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case codigoUnico:
		switch pgErr.ConstraintName {
		case constraintCorreo:
			return service.ErrCorreoOcupado
		case constraintNombreRol:
			return service.ErrNombreRolOcupado
		}
		return service.ErrConflicto
	case codigoReferencia:
		// Al insertar en usuario_roles, la FK falla porque el rol no existe (o se borró a la
		// vez). El caso contrario, borrar un rol asignado, lo distingue EliminarRol
		if pgErr.ConstraintName == constraintRolUsuario {
			return service.ErrRolInexistente
		}
		return service.ErrConflicto
	case codigoCheck, codigoByteInvalido, codigoNoTraducible:
		return service.ErrDatoInvalido
	}
	return err
}

// enTransaccion ejecuta fn dentro de una transacción y la confirma solo si fn no falla
// Al final guarda el evento de auditoría del contexto en la misma transacción, así cada
// método de escritura que pasa por aquí deja su registro
func (p *Postgres) enTransaccion(ctx context.Context, fn func(q *repository.Queries) error) error {
	return pgx.BeginFunc(ctx, p.conexion, func(tx pgx.Tx) error {
		q := p.q.WithTx(tx)
		if err := fn(q); err != nil {
			return err
		}
		return registrarEvento(ctx, q)
	})
}

// --- Usuarios ---

func aUsuario(u repository.Usuario, rolIDs []uuid.UUID) service.Usuario {
	return service.Usuario{
		ID:             u.ID,
		Correo:         u.Correo,
		HashContrasena: []byte(u.HashContrasena),
		Estado:         service.EstadoUsuario(u.Estado),
		RolIDs:         rolIDs,
		UltimoAcceso:   u.UltimoAcceso,
		CreadoEn:       u.CreadoEn,
		ActualizadoEn:  u.ActualizadoEn,
	}
}

// conRoles completa el usuario con los IDs de sus roles
func (p *Postgres) conRoles(ctx context.Context, u repository.Usuario) (service.Usuario, error) {
	rolIDs, err := p.q.RolesDeUsuario(ctx, u.ID)
	if err != nil {
		return service.Usuario{}, traducir(err)
	}
	return aUsuario(u, rolIDs), nil
}

// ObtenerUsuario busca por ID
func (p *Postgres) ObtenerUsuario(ctx context.Context, id uuid.UUID) (service.Usuario, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	u, err := p.q.ObtenerUsuario(ctx, id)
	if err != nil {
		return service.Usuario{}, traducir(err)
	}
	return p.conRoles(ctx, u)
}

// BuscarUsuarioPorCorreo no distingue mayúsculas
func (p *Postgres) BuscarUsuarioPorCorreo(ctx context.Context, correo string) (service.Usuario, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	u, err := p.q.BuscarUsuarioPorCorreo(ctx, correo)
	if err != nil {
		return service.Usuario{}, traducir(err)
	}
	return p.conRoles(ctx, u)
}

// ListarUsuarios devuelve la página pedida, ordenada por fecha de creación y correo, y el total
func (p *Postgres) ListarUsuarios(ctx context.Context, f service.FiltroUsuarios) ([]service.Usuario, int, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	total, err := p.q.ContarUsuarios(ctx, repository.ContarUsuariosParams{Estado: string(f.Estado), Correo: f.Correo})
	if err != nil {
		return nil, 0, traducir(err)
	}
	filas, err := p.q.ListarUsuarios(ctx, repository.ListarUsuariosParams{
		Estado: string(f.Estado),
		Correo: f.Correo,
		// El contrato acota la página a 100000 y el límite a 100, así que caben en int32
		Limite: int32(f.Limite),
		Desde:  int32(max(f.Pagina-1, 0) * f.Limite),
	})
	if err != nil {
		return nil, 0, traducir(err)
	}
	ids := make([]uuid.UUID, len(filas))
	for i, u := range filas {
		ids[i] = u.ID
	}
	asignaciones, err := p.q.RolesDeUsuarios(ctx, ids)
	if err != nil {
		return nil, 0, traducir(err)
	}
	roles := map[uuid.UUID][]uuid.UUID{}
	for _, a := range asignaciones {
		roles[a.UsuarioID] = append(roles[a.UsuarioID], a.RolID)
	}
	usuarios := make([]service.Usuario, len(filas))
	for i, u := range filas {
		usuarios[i] = aUsuario(u, roles[u.ID])
		if usuarios[i].RolIDs == nil {
			usuarios[i].RolIDs = []uuid.UUID{}
		}
	}
	return usuarios, int(total), nil
}

// CrearUsuario guarda la cuenta y sus roles en una sola transacción
// Un correo repetido, sin distinguir mayúsculas, se rechaza con ErrConflicto
func (p *Postgres) CrearUsuario(ctx context.Context, u service.Usuario) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		err := q.CrearUsuario(ctx, repository.CrearUsuarioParams{
			ID:             u.ID,
			Correo:         u.Correo,
			HashContrasena: string(u.HashContrasena),
			Estado:         string(u.Estado),
			UltimoAcceso:   u.UltimoAcceso,
			CreadoEn:       u.CreadoEn,
			ActualizadoEn:  u.ActualizadoEn,
		})
		if err != nil {
			return err
		}
		return asignarRoles(ctx, q, u.ID, u.RolIDs)
	}))
}

// ActualizarUsuario reemplaza el usuario completo, incluidos sus roles, en una sola transacción
// Si el cambio deja al sistema sin administradores activos, lo deshace y devuelve ErrSinAdministradores
func (p *Postgres) ActualizarUsuario(ctx context.Context, u service.Usuario) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		// Bloquea la fila del rol administrador, así dos cambios que podrían dejar al
		// sistema sin administradores no corren a la vez y el segundo ve lo que hizo el primero
		adminID, err := q.BloquearRolPorNombre(ctx, service.RolAdministrador)
		hayRolAdmin := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var adminsAntes int64
		if hayRolAdmin {
			if adminsAntes, err = q.ContarUsuariosActivosConRol(ctx, adminID); err != nil {
				return err
			}
		}

		filas, err := q.ActualizarUsuario(ctx, repository.ActualizarUsuarioParams{
			ID:            u.ID,
			Correo:        u.Correo,
			Estado:        string(u.Estado),
			ActualizadoEn: u.ActualizadoEn,
		})
		if err != nil {
			return err
		}
		if filas == 0 {
			return service.ErrNoEncontrado
		}
		if err := q.QuitarRolesDeUsuario(ctx, u.ID); err != nil {
			return err
		}
		if err := asignarRoles(ctx, q, u.ID, u.RolIDs); err != nil {
			return err
		}

		// Si antes había administradores activos y con este cambio no queda ninguno, se deshace
		if hayRolAdmin && adminsAntes > 0 {
			adminsDespues, err := q.ContarUsuariosActivosConRol(ctx, adminID)
			if err != nil {
				return err
			}
			if adminsDespues == 0 {
				return service.ErrSinAdministradores
			}
		}
		return nil
	}))
}

// RegistrarAcceso cambia solo el último acceso del usuario
func (p *Postgres) RegistrarAcceso(ctx context.Context, id uuid.UUID, cuando time.Time) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	filas, err := p.q.RegistrarAcceso(ctx, repository.RegistrarAccesoParams{ID: id, UltimoAcceso: &cuando})
	if err != nil {
		return traducir(err)
	}
	if filas == 0 {
		return service.ErrNoEncontrado
	}
	return nil
}

func asignarRoles(ctx context.Context, q *repository.Queries, usuarioID uuid.UUID, rolIDs []uuid.UUID) error {
	if len(rolIDs) == 0 {
		return nil
	}
	return q.AsignarRolesAUsuario(ctx, repository.AsignarRolesAUsuarioParams{UsuarioID: usuarioID, RolIds: rolIDs})
}

// ContarUsuariosConRol cuenta a todos los usuarios que tienen el rol, en cualquier estado
func (p *Postgres) ContarUsuariosConRol(ctx context.Context, rolID uuid.UUID) (int, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	n, err := p.q.ContarUsuariosConRol(ctx, rolID)
	return int(n), traducir(err)
}

// ContarUsuariosActivosConRol cuenta a los usuarios activos que tienen el rol
func (p *Postgres) ContarUsuariosActivosConRol(ctx context.Context, rolID uuid.UUID) (int, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	n, err := p.q.ContarUsuariosActivosConRol(ctx, rolID)
	return int(n), traducir(err)
}

// --- Roles ---

func aRol(r repository.Rol, permisos []string) service.Rol {
	if permisos == nil {
		permisos = []string{}
	}
	return service.Rol{
		ID:            r.ID,
		Nombre:        r.Nombre,
		Descripcion:   r.Descripcion,
		Permisos:      permisos,
		CreadoEn:      r.CreadoEn,
		ActualizadoEn: r.ActualizadoEn,
	}
}

func (p *Postgres) conPermisos(ctx context.Context, r repository.Rol) (service.Rol, error) {
	permisos, err := p.q.PermisosDeRol(ctx, r.ID)
	if err != nil {
		return service.Rol{}, traducir(err)
	}
	return aRol(r, permisos), nil
}

// ListarRoles devuelve todos los roles ordenados por nombre
func (p *Postgres) ListarRoles(ctx context.Context) ([]service.Rol, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	filas, err := p.q.ListarRoles(ctx)
	if err != nil {
		return nil, traducir(err)
	}
	ids := make([]uuid.UUID, len(filas))
	for i, r := range filas {
		ids[i] = r.ID
	}
	todos, err := p.q.PermisosDeRoles(ctx, ids)
	if err != nil {
		return nil, traducir(err)
	}
	permisos := map[uuid.UUID][]string{}
	for _, rp := range todos {
		permisos[rp.RolID] = append(permisos[rp.RolID], rp.Permiso)
	}
	roles := make([]service.Rol, len(filas))
	for i, r := range filas {
		roles[i] = aRol(r, permisos[r.ID])
	}
	return roles, nil
}

// ObtenerRol busca por ID
func (p *Postgres) ObtenerRol(ctx context.Context, id uuid.UUID) (service.Rol, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	r, err := p.q.ObtenerRol(ctx, id)
	if err != nil {
		return service.Rol{}, traducir(err)
	}
	return p.conPermisos(ctx, r)
}

// BuscarRolPorNombre busca por nombre exacto
func (p *Postgres) BuscarRolPorNombre(ctx context.Context, nombre string) (service.Rol, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	r, err := p.q.BuscarRolPorNombre(ctx, nombre)
	if err != nil {
		return service.Rol{}, traducir(err)
	}
	return p.conPermisos(ctx, r)
}

// CrearRol guarda el rol y sus permisos en una sola transacción
func (p *Postgres) CrearRol(ctx context.Context, r service.Rol) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		err := q.CrearRol(ctx, repository.CrearRolParams{
			ID:            r.ID,
			Nombre:        r.Nombre,
			Descripcion:   r.Descripcion,
			CreadoEn:      r.CreadoEn,
			ActualizadoEn: r.ActualizadoEn,
		})
		if err != nil {
			return err
		}
		return agregarPermisos(ctx, q, r.ID, r.Permisos)
	}))
}

// ActualizarRol reemplaza el rol completo, incluidos sus permisos, en una sola transacción
func (p *Postgres) ActualizarRol(ctx context.Context, r service.Rol) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		filas, err := q.ActualizarRol(ctx, repository.ActualizarRolParams{
			ID:            r.ID,
			Nombre:        r.Nombre,
			Descripcion:   r.Descripcion,
			ActualizadoEn: r.ActualizadoEn,
		})
		if err != nil {
			return err
		}
		if filas == 0 {
			return service.ErrNoEncontrado
		}
		if err := q.QuitarPermisosDeRol(ctx, r.ID); err != nil {
			return err
		}
		return agregarPermisos(ctx, q, r.ID, r.Permisos)
	}))
}

func agregarPermisos(ctx context.Context, q *repository.Queries, rolID uuid.UUID, permisos []string) error {
	if len(permisos) == 0 {
		return nil
	}
	return q.AgregarPermisosARol(ctx, repository.AgregarPermisosARolParams{RolID: rolID, Permisos: permisos})
}

// EliminarRol borra el rol, si está asignado a algún usuario la base lo rechaza con ErrConflicto
func (p *Postgres) EliminarRol(ctx context.Context, id uuid.UUID) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	err := p.enTransaccion(ctx, func(q *repository.Queries) error {
		filas, err := q.EliminarRol(ctx, id)
		if err == nil && filas == 0 {
			return service.ErrNoEncontrado
		}
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == codigoReferencia {
		// Alguien asignó el rol después de que el service contó sus usuarios
		return service.ErrRolAsignado
	}
	return traducir(err)
}

// --- Perfiles ---

// ObtenerPerfil busca el perfil del usuario
func (p *Postgres) ObtenerPerfil(ctx context.Context, usuarioID uuid.UUID) (service.Perfil, error) {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	f, err := p.q.ObtenerPerfil(ctx, usuarioID)
	if err != nil {
		return service.Perfil{}, traducir(err)
	}
	atributos := map[string]any{}
	if err := json.Unmarshal(f.Atributos, &atributos); err != nil {
		return service.Perfil{}, fmt.Errorf("atributos del perfil ilegibles: %w", err)
	}
	return service.Perfil{
		UsuarioID:     f.UsuarioID,
		Nombre:        f.Nombre,
		Apellido:      f.Apellido,
		Telefono:      f.Telefono,
		FotoURL:       f.FotoURL,
		Atributos:     atributos,
		ActualizadoEn: f.ActualizadoEn,
	}, nil
}

// GuardarPerfil crea o reemplaza el perfil del usuario
func (p *Postgres) GuardarPerfil(ctx context.Context, perfil service.Perfil) error {
	ctx, cancelar := p.conPlazo(ctx)
	defer cancelar()
	atributos := perfil.Atributos
	if atributos == nil {
		atributos = map[string]any{}
	}
	datos, err := json.Marshal(atributos)
	if err != nil {
		return fmt.Errorf("atributos del perfil inválidos: %w", err)
	}
	return traducir(p.enTransaccion(ctx, func(q *repository.Queries) error {
		return q.GuardarPerfil(ctx, repository.GuardarPerfilParams{
			UsuarioID:     perfil.UsuarioID,
			Nombre:        perfil.Nombre,
			Apellido:      perfil.Apellido,
			Telefono:      perfil.Telefono,
			FotoURL:       perfil.FotoURL,
			Atributos:     datos,
			ActualizadoEn: perfil.ActualizadoEn,
		})
	}))
}
