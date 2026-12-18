package api

import "net/http"

// Perfiles: perfiles:operar, o el propio usuario sobre su perfil
var filasPerfiles = []filaAcceso{
	{"ver perfil ajeno", http.MethodGet, "/api/usuarios/{id}/perfil",
		func(r rolPrueba) string { return rutaAjena[r] + "/perfil" }, nil, conPerfilesOperar},
	{"ver perfil propio", http.MethodGet, "/api/usuarios/{id}/perfil",
		func(r rolPrueba) string { return rutaPropia[r] + "/perfil" }, nil, conSesion},
	{"editar perfil ajeno", http.MethodPut, "/api/usuarios/{id}/perfil",
		func(r rolPrueba) string { return rutaAjena[r] + "/perfil" },
		cuerpoFijo(map[string]string{"nombre": "Ana", "apellido": "Pérez"}), conPerfilesOperar},
	{"editar perfil propio", http.MethodPut, "/api/usuarios/{id}/perfil",
		func(r rolPrueba) string { return rutaPropia[r] + "/perfil" },
		cuerpoFijo(map[string]string{"nombre": "Ana", "apellido": "Pérez"}), conSesion},
}
