package api

import (
	"net/http"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
)

// Servicios y sus credenciales: productos:administrar
var filasServicios = []filaAcceso{
	{"listar servicios", http.MethodGet, "/api/servicios", fija("/api/servicios"), nil, soloAdministrador},
	{"crear servicio", http.MethodPost, "/api/servicios", fija("/api/servicios"),
		cuerpoFijo(map[string]string{"codigo": "reservas", "nombre": "Reservas"}), soloAdministrador},
	{"obtener servicio", http.MethodGet, "/api/servicios/{servicio}", fija(rutaServicioGestor), nil, soloAdministrador},
	{"listar credenciales", http.MethodGet, "/api/servicios/{servicio}/credenciales",
		fija(rutaServicioGestor + "/credenciales"), nil, soloAdministrador},
	{"emitir credencial", http.MethodPost, "/api/servicios/{servicio}/credenciales",
		fija(rutaServicioGestor + "/credenciales"), cuerpoFijo(map[string]string{"descripcion": "CI"}), soloAdministrador},
	{"revocar credencial", http.MethodDelete, "/api/servicios/{servicio}/credenciales/{id}",
		fija(rutaServicioGestor + "/credenciales/" + simulado.IDCredencialGestorDocumental.String()), nil, soloAdministrador},
}

var rutaServicioGestor = "/api/servicios/" + simulado.ServicioGestorDocumental
