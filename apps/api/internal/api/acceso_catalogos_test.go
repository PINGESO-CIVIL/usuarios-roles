package api

import "net/http"

// Catálogos: el registro solo con la credencial del mismo servicio; la consulta con roles:administrar
var filasCatalogos = []filaAcceso{
	{"registrar catálogo propio", http.MethodPut, "/api/catalogos/{servicio}",
		fija("/api/catalogos/gestor-documental"), cuerpoFijo(catalogoEjemplo), soloSuServicio},
	{"registrar catálogo de otro servicio", http.MethodPut, "/api/catalogos/{servicio}",
		fija("/api/catalogos/usuarios-roles"), cuerpoFijo(catalogoEjemplo), otroServicio},
	{"listar catálogos", http.MethodGet, "/api/catalogos", fija("/api/catalogos"), nil, soloAdministrador},
	{"obtener catálogo", http.MethodGet, "/api/catalogos/{servicio}",
		fija("/api/catalogos/gestor-documental"), nil, soloAdministrador},
}

// catalogoEjemplo es un catálogo válido del gestor-documental
var catalogoEjemplo = map[string]any{"permisos": []map[string]any{{
	"codigo": "documentos:leer", "descripcion": "Listar y descargar documentos",
	"endpoints": []map[string]string{{"metodo": "GET", "ruta": "/api/documentos"}},
}}}
