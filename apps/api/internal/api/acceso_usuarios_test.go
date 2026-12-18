package api

import (
	"net/http"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
)

// Usuarios: usuarios:administrar, y roles:administrar para la asignación de roles
var filasUsuarios = []filaAcceso{
	{"listar usuarios", http.MethodGet, "/api/usuarios", fija("/api/usuarios"), nil, soloAdministrador},
	{"crear usuario", http.MethodPost, "/api/usuarios", fija("/api/usuarios"),
		cuerpoFijo(map[string]string{"correo": "nueva@ejemplo.cl", "contrasena": "una-clave-segura"}), soloAdministrador},
	{"obtener usuario", http.MethodGet, "/api/usuarios/{id}", fija(rutaOperador), nil, soloAdministrador},
	{"actualizar usuario", http.MethodPatch, "/api/usuarios/{id}", fija(rutaOperador),
		cuerpoFijo(map[string]string{"estado": "bloqueado"}), soloAdministrador},
	{"desactivar usuario", http.MethodDelete, "/api/usuarios/{id}", fija(rutaOperador), nil, soloAdministrador},
	{"roles de un usuario", http.MethodGet, "/api/usuarios/{id}/roles", fija(rutaOperador + "/roles"), nil, soloAdministrador},
	{"asignar roles", http.MethodPut, "/api/usuarios/{id}/roles", fija(rutaOperador + "/roles"),
		cuerpoFijo(map[string]any{"roles": []string{idRolUsuario}}), soloAdministrador},

	// Asignación de roles por producto: roles:administrar
	{"roles de un usuario en un producto", http.MethodGet, "/api/productos/{producto}/usuarios/{id}/roles",
		fija(rutaGestor + "/usuarios/" + idLectorDocumentos + "/roles"), nil, soloAdministrador},
	{"asignar roles en un producto", http.MethodPut, "/api/productos/{producto}/usuarios/{id}/roles",
		fija(rutaGestor + "/usuarios/" + idLectorDocumentos + "/roles"),
		cuerpoFijo(map[string]any{"roles": []string{simulado.IDRolEditorGestor.String()}}), soloAdministrador},
}

// idLectorDocumentos es la cuenta lector-documentos@dev.local del seed
const idLectorDocumentos = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
