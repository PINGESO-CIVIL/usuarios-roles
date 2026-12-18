package api

import (
	"net/http"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
)

// Roles: roles:administrar, salvo el catálogo propio de permisos, que ve cualquier sesión
var filasRoles = []filaAcceso{
	{"listar permisos", http.MethodGet, "/api/permisos", fija("/api/permisos"), nil, conSesion},
	{"listar roles", http.MethodGet, "/api/roles", fija("/api/roles"), nil, soloAdministrador},
	{"crear rol", http.MethodPost, "/api/roles", fija("/api/roles"),
		cuerpoFijo(map[string]any{"nombre": "recepcionista", "permisos": []string{"reservas:operar"}}), soloAdministrador},
	{"obtener rol", http.MethodGet, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario), nil, soloAdministrador},
	{"actualizar rol", http.MethodPatch, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario),
		cuerpoFijo(map[string]string{"descripcion": "Otra descripción"}), soloAdministrador},
	{"eliminar rol", http.MethodDelete, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario), nil, soloAdministrador},

	// Roles por producto: roles:administrar (el alcance por producto del token llega en M3 y M4)
	{"listar roles de un producto", http.MethodGet, "/api/productos/{producto}/roles",
		fija(rutaGestor + "/roles"), nil, soloAdministrador},
	{"crear rol en un producto", http.MethodPost, "/api/productos/{producto}/roles", fija(rutaGestor + "/roles"),
		cuerpoFijo(map[string]any{"nombre": "auditor", "permisos": []string{"documentos:leer"}}), soloAdministrador},
	{"obtener rol de un producto", http.MethodGet, "/api/productos/{producto}/roles/{id}",
		fija(rutaRolGestor), nil, soloAdministrador},
	{"actualizar rol de un producto", http.MethodPatch, "/api/productos/{producto}/roles/{id}",
		fija(rutaRolGestor), cuerpoFijo(map[string]string{"descripcion": "Otra descripción"}), soloAdministrador},
	{"eliminar rol de un producto", http.MethodDelete, "/api/productos/{producto}/roles/{id}",
		fija(rutaRolGestor), nil, soloAdministrador},
}

// Rutas del producto de ejemplo del simulador
var (
	rutaGestor    = "/api/productos/" + simulado.ProductoGestorDocumental
	rutaRolGestor = rutaGestor + "/roles/" + simulado.IDRolLectorGestor.String()
)
