package service

import "errors"

// Causas de error del service, la capa HTTP las traduce a códigos de estado
var (
	ErrNoEncontrado   = errors.New("no encontrado")
	ErrConflicto      = errors.New("conflicto")
	ErrValidacion     = errors.New("datos inválidos")
	ErrCredenciales   = errors.New("credenciales inválidas")
	ErrCuentaNoActiva = errors.New("cuenta no activa")
	ErrNoAutenticado  = errors.New("no autenticado")
	ErrSinPermiso     = errors.New("sin permiso")
	// ErrDemasiadosIntentos lo devuelve el login cuando el correo está bloqueado por fallos
	ErrDemasiadosIntentos = errors.New("demasiados intentos")
	// ErrSinAdministradores lo devuelve el store cuando un cambio deja al sistema sin administradores activos
	ErrSinAdministradores = errors.New("sin administradores activos")
)

// Errores que el store devuelve cuando la base rechaza un cambio. Ya traen el mensaje para el
// cliente y su causa es ErrConflicto o ErrValidacion, así que errors.Is sigue funcionando
var (
	// ErrCorreoOcupado: otro usuario ya tiene ese correo, sin distinguir mayúsculas
	ErrCorreoOcupado = nuevoError(ErrConflicto, "Ya existe un usuario con ese correo")
	// ErrNombreRolOcupado: otro rol ya tiene ese nombre
	ErrNombreRolOcupado = nuevoError(ErrConflicto, mensajeNombreOcupado)
	// ErrRolAsignado: se intentó borrar un rol que algún usuario tiene asignado
	ErrRolAsignado = nuevoError(ErrConflicto, mensajeRolAsignado)
	// ErrRolInexistente: se intentó asignar un rol que no existe o que se borró a la vez
	ErrRolInexistente = nuevoError(ErrValidacion, "El rol no existe")
	// ErrDatoInvalido: la base rechazó un valor (una restricción CHECK o un byte nulo)
	ErrDatoInvalido = nuevoError(ErrValidacion, "Los datos no son válidos para la base")
)

// ErrorNegocio es un error con un mensaje apto para mostrar al cliente
// Su causa es una de las variables de arriba
type ErrorNegocio struct {
	causa   error
	mensaje string
}

func (e *ErrorNegocio) Error() string { return e.mensaje }

// Unwrap permite usar errors.Is contra la causa
func (e *ErrorNegocio) Unwrap() error { return e.causa }

func nuevoError(causa error, mensaje string) error {
	return &ErrorNegocio{causa: causa, mensaje: mensaje}
}

// NuevoErrorNegocio arma un error con mensaje para el cliente cuya causa es una de las
// variables Err* de arriba. Lo usan los services que viven fuera de este paquete
func NuevoErrorNegocio(causa error, mensaje string) error {
	return nuevoError(causa, mensaje)
}
