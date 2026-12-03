package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
)

// Sesiones maneja el inicio y cierre de sesión, la validación de tokens y los
// tokens de prueba de desarrollo
type Sesiones struct {
	usuarios     AlmacenUsuarios
	roles        AlmacenRoles
	emisor       *tokens.Emisor
	ahora        Reloj
	costoHash    int
	hashFicticio []byte
	intentos     *intentosLogin
}

// SesionIniciada es el resultado de un login o una renovación
type SesionIniciada struct {
	Usuario UsuarioActual
	Token   string
}

// TokenEmitido es un token con sus claims, para renovaciones y tokens de prueba
type TokenEmitido struct {
	Token    string
	ExpiraEn time.Time
	Claims   tokens.Claims
}

// NuevoSesiones arma el service, costoHash es el costo de bcrypt
func NuevoSesiones(usuarios AlmacenUsuarios, roles AlmacenRoles, emisor *tokens.Emisor, costoHash int, ahora Reloj) (*Sesiones, error) {
	// Hash de una contraseña que nadie tiene, se compara cuando el correo no existe,
	// para que la respuesta tarde lo mismo y no revele qué correos están registrados
	ficticio, err := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), costoHash)
	if err != nil {
		return nil, fmt.Errorf("no se pudo preparar el hash ficticio: %w", err)
	}
	return &Sesiones{
		usuarios: usuarios, roles: roles, emisor: emisor, ahora: ahora, costoHash: costoHash,
		hashFicticio: ficticio, intentos: nuevosIntentosLogin(),
	}, nil
}

// Iniciar valida las credenciales y emite un token, un correo inexistente y una
// contraseña incorrecta dan el mismo error
func (s *Sesiones) Iniciar(ctx context.Context, correo, contrasena string) (SesionIniciada, error) {
	correo = normalizarCorreo(correo)
	// Un correo con demasiados fallos seguidos queda bloqueado un rato, aunque ahora venga
	// la contraseña correcta. Se revisa antes que todo, así responde igual exista o no
	if s.intentos.bloqueado(correo, s.ahora()) {
		return SesionIniciada{}, nuevoError(ErrDemasiadosIntentos,
			"Demasiados intentos fallidos con este correo, espera unos minutos antes de volver a intentar")
	}
	credencialesInvalidas := func() (SesionIniciada, error) {
		s.intentos.fallo(correo, s.ahora())
		return SesionIniciada{}, nuevoError(ErrCredenciales, "Correo o contraseña incorrectos")
	}
	// bcrypt ignora lo que pasa de 72 bytes: sin este rechazo, una contraseña de 72 bytes
	// seguida de cualquier cosa entraría. Va antes de buscar el correo para no revelar si existe
	if len(contrasena) > largoMaximoContrasena {
		return credencialesInvalidas()
	}

	u, err := s.usuarios.BuscarUsuarioPorCorreo(ctx, correo)
	if errors.Is(err, ErrNoEncontrado) {
		_ = bcrypt.CompareHashAndPassword(s.hashFicticio, []byte(contrasena))
		return credencialesInvalidas()
	}
	if err != nil {
		return SesionIniciada{}, err
	}
	if bcrypt.CompareHashAndPassword(u.HashContrasena, []byte(contrasena)) != nil {
		return credencialesInvalidas()
	}
	s.intentos.exito(correo)
	// Solo con la contraseña correcta se revela que la cuenta no está activa
	if u.Estado != EstadoActivo {
		return SesionIniciada{}, nuevoError(ErrCuentaNoActiva, "La cuenta no está activa")
	}

	ahora := s.ahora()
	if err := s.usuarios.RegistrarAcceso(ctx, u.ID, ahora); err != nil {
		return SesionIniciada{}, err
	}
	u.UltimoAcceso = &ahora

	d, roles, err := detalle(ctx, s.roles, u)
	if err != nil {
		return SesionIniciada{}, err
	}
	token, claims, err := s.emisor.Emitir(u.ID.String(), nombres(roles), permisosEfectivos(roles))
	if err != nil {
		return SesionIniciada{}, err
	}
	return SesionIniciada{
		Usuario: UsuarioActual{UsuarioDetalle: d, Permisos: claims.Permisos, ExpiraEn: claims.ExpiresAt.Time},
		Token:   token,
	}, nil
}

// Autenticar valida un token y devuelve la sesión que representa
func (s *Sesiones) Autenticar(_ context.Context, token string) (Sesion, error) {
	noAutenticado := nuevoError(ErrNoAutenticado, "Se requiere una sesión válida")
	claims, err := s.emisor.Validar(token)
	if err != nil {
		return Sesion{}, noAutenticado
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Sesion{}, noAutenticado
	}
	return Sesion{UsuarioID: id, Roles: claims.Roles, Permisos: claims.Permisos, ExpiraEn: claims.ExpiresAt.Time}, nil
}

// Actual devuelve el usuario de la sesión, con los permisos de su token, si el usuario
// ya no existe (por ejemplo, un token de prueba con un usuario inventado) la sesión no vale
func (s *Sesiones) Actual(ctx context.Context) (UsuarioActual, error) {
	sesion, err := sesionObligatoria(ctx)
	if err != nil {
		return UsuarioActual{}, err
	}
	u, err := s.usuarios.ObtenerUsuario(ctx, sesion.UsuarioID)
	if errors.Is(err, ErrNoEncontrado) {
		return UsuarioActual{}, nuevoError(ErrNoAutenticado, "La sesión no corresponde a un usuario registrado")
	}
	if err != nil {
		return UsuarioActual{}, err
	}
	d, _, err := detalle(ctx, s.roles, u)
	if err != nil {
		return UsuarioActual{}, err
	}
	return UsuarioActual{UsuarioDetalle: d, Permisos: sesion.Permisos, ExpiraEn: sesion.ExpiraEn}, nil
}

// Renovar relee de la base el estado, los roles y los permisos del usuario de la sesión
// y emite un token nuevo. Si la cuenta ya no existe o no está activa, la sesión no se renueva
func (s *Sesiones) Renovar(ctx context.Context) (TokenEmitido, error) {
	u, err := s.usuarioActivoDeLaSesion(ctx)
	if err != nil {
		return TokenEmitido{}, err
	}
	_, roles, err := detalle(ctx, s.roles, u)
	if err != nil {
		return TokenEmitido{}, err
	}
	return s.emitir(u.ID, nombres(roles), permisosEfectivos(roles))
}

// CambiarContrasena verifica la contraseña actual, valida la nueva y guarda su hash
// Desde ese momento la contraseña anterior deja de servir para iniciar sesión
func (s *Sesiones) CambiarContrasena(ctx context.Context, actual, nueva string) error {
	u, err := s.usuarioActivoDeLaSesion(ctx)
	if err != nil {
		return err
	}
	if len(actual) > largoMaximoContrasena || bcrypt.CompareHashAndPassword(u.HashContrasena, []byte(actual)) != nil {
		return nuevoError(ErrValidacion, "La contraseña actual no es correcta")
	}
	if err := validarContrasenaNueva(nueva); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(nueva), s.costoHash)
	if err != nil {
		return fmt.Errorf("no se pudo calcular el hash de la contraseña: %w", err)
	}
	ctx = ConEvento(ctx, AccionCambiarContrasena, RecursoUsuario, u.ID, nil)
	err = s.usuarios.CambiarContrasena(ctx, u.ID, hash, s.ahora())
	if errors.Is(err, ErrNoEncontrado) {
		return nuevoError(ErrNoAutenticado, "La sesión no corresponde a un usuario registrado")
	}
	return err
}

// usuarioActivoDeLaSesion lee de la base el usuario de la sesión. Un token vigente no basta:
// si la cuenta se borró, se bloqueó o se desactivó después de emitirlo, la sesión no sirve
// para renovarse ni para cambiar la contraseña
func (s *Sesiones) usuarioActivoDeLaSesion(ctx context.Context) (Usuario, error) {
	sesion, err := sesionObligatoria(ctx)
	if err != nil {
		return Usuario{}, err
	}
	u, err := s.usuarios.ObtenerUsuario(ctx, sesion.UsuarioID)
	if errors.Is(err, ErrNoEncontrado) {
		return Usuario{}, nuevoError(ErrNoAutenticado, "La sesión no corresponde a un usuario registrado")
	}
	if err != nil {
		return Usuario{}, err
	}
	if u.Estado != EstadoActivo {
		return Usuario{}, nuevoError(ErrNoAutenticado, "La cuenta no está activa, hay que volver a iniciar sesión")
	}
	return u, nil
}

// JWKS devuelve las llaves públicas para validar los tokens
func (s *Sesiones) JWKS() []tokens.JWK {
	return s.emisor.JWKS()
}

// SolicitudTokenPrueba pide un token de desarrollo
type SolicitudTokenPrueba struct {
	Roles         []string      // nombres de roles existentes
	PermisosExtra []string      // permisos de otros servicios, con formato <recurso>:<accion>
	UsuarioID     *uuid.UUID    // si falta, se inventa uno
	Duracion      time.Duration // si es cero, se usa JWT_TTL; máximo DuracionMaximaPrueba
}

// DuracionMaximaPrueba es lo más que puede durar un token de prueba
const DuracionMaximaPrueba = 24 * time.Hour

// EmitirTokenPrueba emite un token con los roles pedidos más permisos extra
// Solo se expone con API_ENV=dev
func (s *Sesiones) EmitirTokenPrueba(ctx context.Context, sol SolicitudTokenPrueba) (TokenEmitido, error) {
	duracion := sol.Duracion
	if duracion == 0 {
		duracion = s.emisor.TTL()
	}
	if duracion < 0 || duracion > DuracionMaximaPrueba {
		return TokenEmitido{}, nuevoError(ErrValidacion, "La duración debe ser positiva y de 24 h como máximo")
	}

	var roles []Rol
	for _, nombre := range sol.Roles {
		r, err := s.roles.BuscarRolPorNombre(ctx, nombre)
		if errors.Is(err, ErrNoEncontrado) {
			return TokenEmitido{}, nuevoError(ErrValidacion, fmt.Sprintf("El rol %q no existe", nombre))
		}
		if err != nil {
			return TokenEmitido{}, err
		}
		roles = append(roles, r)
	}
	extra, err := normalizarPermisos(sol.PermisosExtra)
	if err != nil {
		return TokenEmitido{}, err
	}
	permisos := unicosOrdenados(append(permisosEfectivos(roles), extra...))

	id := uuid.New()
	if sol.UsuarioID != nil {
		id = *sol.UsuarioID
	}
	return s.emitirConDuracion(id, unicosOrdenados(nombres(roles)), permisos, duracion)
}

func (s *Sesiones) emitir(id uuid.UUID, roles, permisos []string) (TokenEmitido, error) {
	return s.emitirConDuracion(id, roles, permisos, s.emisor.TTL())
}

func (s *Sesiones) emitirConDuracion(id uuid.UUID, roles, permisos []string, duracion time.Duration) (TokenEmitido, error) {
	token, claims, err := s.emisor.EmitirConDuracion(id.String(), roles, permisos, duracion)
	if err != nil {
		return TokenEmitido{}, err
	}
	return TokenEmitido{Token: token, ExpiraEn: claims.ExpiresAt.Time, Claims: claims}, nil
}
