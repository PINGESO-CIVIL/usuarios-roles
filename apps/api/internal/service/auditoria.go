package service

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Recursos y acciones que quedan en la auditoría
const (
	RecursoUsuario = "usuario"
	RecursoRol     = "rol"
	RecursoPerfil  = "perfil"

	AccionCrear             = "crear"
	AccionActualizar        = "actualizar"
	AccionDesactivar        = "desactivar"
	AccionAsignarRoles      = "asignar_roles"
	AccionCambiarContrasena = "cambiar_contrasena"
	AccionEliminar          = "eliminar"
	AccionGuardar           = "guardar"
)

// Evento es lo que queda registrado por cada cambio: quién lo hizo, qué hizo y sobre qué
// El cuándo lo pone el store al guardarlo
// Detalle nunca lleva contraseñas, hashes ni tokens
type Evento struct {
	ActorID   uuid.UUID // uuid.Nil si el cambio no viene de una sesión, por ejemplo el seed
	Accion    string
	Recurso   string
	RecursoID uuid.UUID
	Detalle   map[string]any
}

// RegistroAuditoria es un evento ya guardado
type RegistroAuditoria struct {
	Evento
	ID         int64
	OcurridoEn time.Time
}

type claveEvento struct{}

// ConEvento deja en el contexto el evento que el store guarda junto con el cambio,
// en la misma transacción: si el cambio falla no queda registro, y si el registro falla
// el cambio se deshace
// El actor sale de la sesión del contexto. Lo usan los services antes de cada escritura
func ConEvento(ctx context.Context, accion, recurso string, recursoID uuid.UUID, detalle map[string]any) context.Context {
	if detalle == nil {
		detalle = map[string]any{}
	}
	ev := Evento{Accion: accion, Recurso: recurso, RecursoID: recursoID, Detalle: detalle}
	if s, ok := SesionDe(ctx); ok {
		ev.ActorID = s.UsuarioID
	}
	return context.WithValue(ctx, claveEvento{}, ev)
}

// EventoDe devuelve el evento que hay que guardar junto con el cambio, si lo hay
// Lo usan los stores en sus métodos de escritura
func EventoDe(ctx context.Context) (Evento, bool) {
	ev, ok := ctx.Value(claveEvento{}).(Evento)
	return ev, ok
}
