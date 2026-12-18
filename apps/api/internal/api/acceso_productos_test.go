package api

import "net/http"

// Productos: productos:administrar para administrarlos y roles:administrar para verlos
var filasProductos = []filaAcceso{
	{"listar productos", http.MethodGet, "/api/productos", fija("/api/productos"), nil, soloAdministrador},
	{"crear producto", http.MethodPost, "/api/productos", fija("/api/productos"),
		cuerpoFijo(map[string]any{"codigo": "reservas_salas", "nombre": "Reservas de salas"}), soloAdministrador},
	{"obtener producto", http.MethodGet, "/api/productos/{producto}", fija(rutaGestor), nil, soloAdministrador},
	{"actualizar producto", http.MethodPatch, "/api/productos/{producto}", fija(rutaGestor),
		cuerpoFijo(map[string]string{"nombre": "Gestor de documentos"}), soloAdministrador},
	{"eliminar producto", http.MethodDelete, "/api/productos/{producto}", fija(rutaGestor), nil, soloAdministrador},
	{"servicios de un producto", http.MethodGet, "/api/productos/{producto}/servicios",
		fija(rutaGestor + "/servicios"), nil, soloAdministrador},
	{"asignar servicios a un producto", http.MethodPut, "/api/productos/{producto}/servicios",
		fija(rutaGestor + "/servicios"), cuerpoFijo(map[string]any{"servicios": []string{"gestor-documental"}}),
		soloAdministrador},
}
