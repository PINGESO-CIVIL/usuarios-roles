package api

import "net/http"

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
}
