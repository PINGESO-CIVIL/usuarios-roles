// Paquete api contiene los handlers HTTP (Huma) y los structs que forman el contrato
// Solo traduce HTTP: las reglas de negocio viven en internal/service
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/danielgtaylor/huma/v2/validation"
)

// Cada patternDescription del contrato es una frase completa con un ejemplo, y el 422 de un
// valor mal formado la usa tal cual en vez de "expected string to be ..."
func init() {
	validation.MsgExpectedBePattern = "%s"
}

// Titulo y Version identifican el contrato publicado en contracts/openapi.yaml
const (
	Titulo  = "API Usuarios y Roles"
	Version = "0.3.0"
)

// VerificadorBD comprueba que la base de datos responde. pgxpool.Pool lo cumple
type VerificadorBD interface {
	Ping(ctx context.Context) error
}

// Dependencias agrupa lo que los handlers necesitan para funcionar
type Dependencias struct {
	BD           VerificadorBD
	PublicarDocs bool // true en dev y test: publica /api/docs y el spec
	// RegistrarDev agrega POST /api/dev/tokens. Solo debe ser true con API_ENV=dev
	// (y al generar el contrato)
	RegistrarDev bool
	// OrigenesPermitidos son el origen de FRONTEND_URL y los de ORIGENES_PERMITIDOS: las
	// operaciones que cambian datos con la cookie de sesión solo se aceptan desde el mismo
	// origen de la petición o desde uno de estos (protección contra CSRF)
	OrigenesPermitidos []string
	// Registro es el logger de las peticiones, si es nil se usa slog.Default()
	Registro *slog.Logger

	Sesiones   ServicioSesiones
	Desarrollo ServicioDesarrollo
	Usuarios   ServicioUsuarios
	Roles      ServicioRoles
	Perfiles   ServicioPerfiles

	// Catálogo de permisos y roles por producto (Hito 3). Hasta M2, M3 y M4 los responde
	// internal/simulado con datos de ejemplo
	Productos     ServicioProductos
	Servicios     ServicioRegistroServicios
	Credenciales  ServicioCredenciales
	Catalogo      ServicioCatalogo
	RolesProducto ServicioRolesProducto
}

// Nombres de los esquemas de seguridad del contrato
const (
	esquemaCookie   = "cookieSesion"
	esquemaBearer   = "bearer"
	esquemaServicio = "credencialServicio"
)

// NuevoServidor arma el router con todas las rutas y devuelve también la API de Huma,
// que se usa para generar el contrato OpenAPI
func NuevoServidor(dep Dependencias) (http.Handler, huma.API) {
	mux := http.NewServeMux()

	cfg := huma.DefaultConfig(Titulo, Version)
	cfg.Info.Description = "Servicio de identidad de la LPS (PT 6, grupo 6): sesiones, usuarios, roles, " +
		"perfiles y emisión de JWT RS256.\n\n" +
		"Cada operación declara en `x-permiso` lo que exige: `publico`, `autenticado` o un permiso " +
		"`<recurso>:<accion>`. Sin token válido se responde 401; con token pero sin permiso, 403.\n\n" +
		"El token viaja en la cookie `sesion` (navegador) o en `Authorization: Bearer` (entre servicios). " +
		"Los demás servicios lo validan con las llaves de `/.well-known/jwks.json`.\n\n" +
		"`x-permiso: servicio` marca la única operación que se llama con una credencial de servicio " +
		"(`srv_<id>_<secreto>`) en vez de un JWT: el registro del catálogo de permisos."
	if dep.PublicarDocs {
		cfg.DocsPath = "/api/docs"
		cfg.OpenAPIPath = "/api/openapi"
	} else {
		cfg.DocsPath = ""
		cfg.OpenAPIPath = ""
		cfg.SchemasPath = ""
	}
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		esquemaCookie: {
			Type: "apiKey", In: "cookie", Name: nombreCookie,
			Description: "JWT en la cookie de sesión (HttpOnly, Secure, SameSite=Lax), que fija POST /api/sesiones.",
		},
		esquemaBearer: {
			Type: "http", Scheme: "bearer", BearerFormat: "JWT",
			Description: "JWT en `Authorization: Bearer <token>`, para llamadas entre servicios.",
		},
		esquemaServicio: {
			Type: "http", Scheme: "bearer", BearerFormat: "srv_<id>_<secreto>",
			Description: "Credencial de un servicio en `Authorization: Bearer srv_<id>_<secreto>`. La emite un " +
				"administrador (POST /api/servicios/{servicio}/credenciales) y solo sirve para registrar el " +
				"catálogo de ese servicio (PUT /api/catalogos/{servicio}).",
		},
	}

	api := humago.New(mux, cfg)
	api.UseMiddleware(middlewareOrigen(api, dep.OrigenesPermitidos))
	api.UseMiddleware(middlewareAutenticacion(api, dep.Sesiones, dep.Credenciales))

	registrarSalud(api, dep.BD)
	registrarSesiones(api, dep.Sesiones, dep.Productos)
	registrarUsuarios(api, dep.Usuarios)
	registrarRoles(api, dep.Roles)
	registrarPerfiles(api, dep.Perfiles)
	registrarProductos(api, dep.Productos)
	registrarServicios(api, dep.Servicios)
	registrarCatalogos(api, dep.Catalogo)
	registrarRolesProducto(api, dep.RolesProducto)
	if dep.RegistrarDev {
		registrarDesarrollo(api, dep.Desarrollo, dep.Productos)
	}

	registro := func() *slog.Logger {
		if dep.Registro != nil {
			return dep.Registro
		}
		return slog.Default()
	}
	return conRegistro(mux, registro), api
}
