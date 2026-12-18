// Paquete simulado responde las operaciones nuevas del contrato 0.3.0 (catálogo de permisos y
// roles por producto) con datos de ejemplo, mientras M1 a M4 construyen la lógica real
// No guarda nada: cada respuesta sale de los datos fijos de este archivo y de la petición.
// Se borra cuando los services reales lo reemplacen
package simulado

import (
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// Códigos de ejemplo
const (
	ProductoGestorDocumental = "gestor_documental"
	ServicioGestorDocumental = "gestor-documental"
)

// CredencialGestorDocumental es la única credencial que acepta el simulador: la del servicio
// gestor-documental. Sirve para probar PUT /api/catalogos/gestor-documental y solo se acepta
// con API_ENV=dev o test; en cualquier otro entorno responde 401 como una credencial inválida
const CredencialGestorDocumental = "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3_simulado-solo-para-pruebas-no-es-secreto"

// IDs fijos de los datos de ejemplo
var (
	IDCredencialGestorDocumental = uuid.MustParse("0d6f3a1c-9b8e-4f7a-a2c5-d8e1f4b7a0c3")
	IDRolLectorGestor            = uuid.MustParse("66666666-6666-4666-8666-666666666666")
	IDRolEditorGestor            = uuid.MustParse("77777777-7777-4777-8777-777777777777")
)

// momento es la fecha de todos los datos de ejemplo
var momento = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

var (
	servicioPropio  = service.ServicioResumen{Codigo: service.ServicioPropio, Nombre: "Usuarios y Roles"}
	servicioGestor  = service.ServicioResumen{Codigo: ServicioGestorDocumental, Nombre: "Gestor Documental"}
	todosServicios  = []service.ServicioResumen{servicioGestor, servicioPropio}
	soloGestor      = []service.ServicioResumen{servicioGestor}
	descripcionesSv = map[string]string{
		service.ServicioPropio:   "Servicio de identidad: sesiones, usuarios, roles y perfiles",
		ServicioGestorDocumental: "Carga, consulta y auditoría de documentos",
	}
)

func productos() []service.Producto {
	return []service.Producto{
		{
			Codigo: ProductoGestorDocumental, Nombre: "Gestor Documental",
			Descripcion: "Aplicación del Gestor Documental", Servicios: soloGestor,
			CreadoEn: momento, ActualizadoEn: momento,
		},
		{
			Codigo: service.ProductoPorDefecto, Nombre: "Producto por defecto",
			Descripcion: "Roles de antes del catálogo; usa todos los servicios", Servicios: todosServicios,
			CreadoEn: momento, ActualizadoEn: momento,
		},
	}
}

func servicios() []service.ServicioRegistrado {
	activos := func(codigo string) int {
		total := 0
		for _, p := range catalogos()[codigo].Permisos {
			if p.Estado == service.PermisoActivo {
				total++
			}
		}
		return total
	}
	resultado := []service.ServicioRegistrado{}
	for _, s := range todosServicios {
		actualizado := momento
		resultado = append(resultado, service.ServicioRegistrado{
			Codigo: s.Codigo, Nombre: s.Nombre, Descripcion: descripcionesSv[s.Codigo],
			PermisosActivos: activos(s.Codigo), CatalogoActualizadoEn: &actualizado, CreadoEn: momento,
		})
	}
	return resultado
}

func catalogos() map[string]service.CatalogoServicio {
	actualizado := momento
	retirado := momento.Add(-24 * time.Hour)
	activo := func(codigo, descripcion string, endpoints ...service.Endpoint) service.PermisoCatalogo {
		return service.PermisoCatalogo{Codigo: codigo, Descripcion: descripcion, Endpoints: endpoints, Estado: service.PermisoActivo}
	}
	ep := func(metodo, ruta string) service.Endpoint { return service.Endpoint{Metodo: metodo, Ruta: ruta} }

	auditar := activo("documentos:auditar", "Ver el historial de cambios de un documento",
		ep("GET", "/api/documentos/{id}/historial"))
	auditar.Estado, auditar.RetiradoEn = service.PermisoRetirado, &retirado

	return map[string]service.CatalogoServicio{
		ServicioGestorDocumental: {Servicio: servicioGestor, ActualizadoEn: &actualizado, Permisos: []service.PermisoCatalogo{
			auditar,
			activo("documentos:leer", "Listar y descargar documentos",
				ep("GET", "/api/documentos"), ep("GET", "/api/documentos/{id}")),
			activo("documentos:operar", "Cargar y eliminar documentos",
				ep("POST", "/api/documentos"), ep("DELETE", "/api/documentos/{id}")),
		}},
		service.ServicioPropio: {Servicio: servicioPropio, ActualizadoEn: &actualizado, Permisos: []service.PermisoCatalogo{
			activo(service.PermisoPerfilesOperar, "Ver y editar el perfil de cualquier usuario",
				ep("GET", "/api/usuarios/{id}/perfil"), ep("PUT", "/api/usuarios/{id}/perfil")),
			activo(service.PermisoProductosAdministrar, "Crear productos, asignarles servicios y emitir credenciales de servicio",
				ep("GET", "/api/productos"), ep("POST", "/api/productos"), ep("POST", "/api/servicios")),
			activo(service.PermisoRolesAdministrar, "Crear, editar y eliminar roles, y asignarlos a usuarios",
				ep("GET", "/api/roles"), ep("POST", "/api/roles"), ep("PUT", "/api/usuarios/{id}/roles")),
			activo(service.PermisoUsuariosAdministrar, "Crear, editar, desactivar y listar usuarios",
				ep("GET", "/api/usuarios"), ep("POST", "/api/usuarios")),
		}},
	}
}

// rolesDe son los roles de ejemplo de cada producto: en por_defecto, los del seed
func rolesDe(producto string) []service.Rol {
	if producto == service.ProductoPorDefecto {
		roles := memoria.RolesSeed()
		for i := range roles {
			roles[i].CreadoEn, roles[i].ActualizadoEn = momento, momento
		}
		return roles
	}
	if producto == ProductoGestorDocumental {
		return []service.Rol{
			{ID: IDRolEditorGestor, Nombre: "editor", Descripcion: "Carga y consulta documentos",
				Permisos: []string{"documentos:leer", "documentos:operar"}, CreadoEn: momento, ActualizadoEn: momento},
			{ID: IDRolLectorGestor, Nombre: "lector", Descripcion: "Consulta documentos",
				Permisos: []string{"documentos:leer"}, CreadoEn: momento, ActualizadoEn: momento},
		}
	}
	return nil
}

// asignaciones son los roles de ejemplo de cada usuario del seed, por producto
var asignaciones = map[string]map[uuid.UUID][]uuid.UUID{
	service.ProductoPorDefecto: {
		memoria.IDUsuarioAdmin:              {memoria.IDRolAdministrador},
		memoria.IDUsuarioOperador:           {memoria.IDRolOperador},
		memoria.IDUsuarioUsuario:            {memoria.IDRolUsuario},
		memoria.IDUsuarioBloqueado:          {},
		memoria.IDUsuarioLectorDocumentos:   {memoria.IDRolLectorDocumentos},
		memoria.IDUsuarioOperadorDocumentos: {memoria.IDRolOperadorDocumentos},
	},
	ProductoGestorDocumental: {
		memoria.IDUsuarioLectorDocumentos:   {IDRolLectorGestor},
		memoria.IDUsuarioOperadorDocumentos: {IDRolEditorGestor},
	},
}
