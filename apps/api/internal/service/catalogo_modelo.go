package service

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Tipos del catálogo de permisos y de los roles por producto (Hito 3, M0)
// Los usa el contrato de internal/api. La lógica real llega en M2 (catálogo y credencial),
// M3 (productos, roles y asignación) y M4 (token); mientras tanto responde internal/simulado

// ProductoPorDefecto es el producto de los roles y asignaciones de antes del catálogo
// Un login sin producto entra aquí, y aquí viven el administrador global y productos:administrar
const ProductoPorDefecto = "por_defecto"

// ServicioPropio es el código con que el servicio de identidad registra sus propios permisos
const ServicioPropio = "usuarios-roles"

// ServicioResumen es la referencia a un servicio dentro de un producto o de un catálogo
type ServicioResumen struct {
	Codigo string
	Nombre string
}

// Producto agrupa los servicios que usa una aplicación y los roles que se arman con sus permisos
type Producto struct {
	Codigo        string
	Nombre        string
	Descripcion   string
	Servicios     []ServicioResumen
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// NuevoProducto son los datos de un producto nuevo
type NuevoProducto struct {
	Codigo      string
	Nombre      string
	Descripcion string
	Servicios   []string
}

// CambiosProducto son los campos editables de un producto, nil deja el valor como está
type CambiosProducto struct {
	Nombre      *string
	Descripcion *string
}

// ServicioRegistrado es un servicio que puede registrar su catálogo de permisos
type ServicioRegistrado struct {
	Codigo                string
	Nombre                string
	Descripcion           string
	PermisosActivos       int
	CatalogoActualizadoEn *time.Time
	CreadoEn              time.Time
}

// NuevoServicio son los datos de un servicio nuevo
type NuevoServicio struct {
	Codigo      string
	Nombre      string
	Descripcion string
}

// Credencial es una credencial de servicio sin su secreto
type Credencial struct {
	ID          uuid.UUID
	Servicio    string
	Descripcion string
	CreadaEn    time.Time
	RevocadaEn  *time.Time
	UltimoUso   *time.Time
}

// CredencialEmitida es una credencial recién creada: Secreto se muestra solo esta vez
// y el servicio guarda únicamente su hash
type CredencialEmitida struct {
	Credencial
	Secreto string
}

// Endpoint es una operación HTTP de un servicio que exige un permiso
type Endpoint struct {
	Metodo string
	Ruta   string
}

// EstadoPermiso indica si un permiso sigue en el catálogo de su servicio
type EstadoPermiso string

// Estados de un permiso del catálogo. Un permiso retirado se mantiene en los roles que ya
// lo tienen (E6), pero no se puede agregar a un rol
const (
	PermisoActivo   EstadoPermiso = "activo"
	PermisoRetirado EstadoPermiso = "retirado"
)

// PermisoCatalogo es un permiso registrado por un servicio
type PermisoCatalogo struct {
	Codigo      string
	Descripcion string
	Endpoints   []Endpoint
	Estado      EstadoPermiso
	RetiradoEn  *time.Time
}

// CatalogoServicio son los permisos de un servicio
type CatalogoServicio struct {
	Servicio      ServicioResumen
	ActualizadoEn *time.Time
	Permisos      []PermisoCatalogo
}

// PermisoDeclarado es un permiso tal como lo envía un servicio al registrar su catálogo
type PermisoDeclarado struct {
	Codigo      string
	Descripcion string
	Endpoints   []Endpoint
}

// RegistroCatalogo reemplaza el catálogo completo de un servicio (E10)
type RegistroCatalogo struct {
	Servicio string
	// IdempotencyKey es opcional: la misma clave con el mismo catálogo devuelve la misma respuesta
	IdempotencyKey string
	Permisos       []PermisoDeclarado
}

// ResultadoCatalogo es el catálogo que quedó y lo que cambió respecto del anterior
type ResultadoCatalogo struct {
	Servicio     string
	Permisos     []PermisoCatalogo
	Agregados    []string
	Actualizados []string
	Retirados    []string
	Reactivados  []string
}

type claveServicio struct{}

// ConServicio guarda en el contexto el código del servicio autenticado con su credencial
func ConServicio(ctx context.Context, servicio string) context.Context {
	return context.WithValue(ctx, claveServicio{}, servicio)
}

// ServicioDe recupera el servicio autenticado del contexto, si lo hay
func ServicioDe(ctx context.Context) (string, bool) {
	s, ok := ctx.Value(claveServicio{}).(string)
	return s, ok
}
