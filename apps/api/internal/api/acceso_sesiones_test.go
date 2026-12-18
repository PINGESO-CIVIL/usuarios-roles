package api

import "net/http"

// Sesiones, JWKS y tokens de prueba: públicas o con cualquier sesión válida
var filasSesiones = []filaAcceso{
	{"jwks", http.MethodGet, "/.well-known/jwks.json", fija("/.well-known/jwks.json"), nil, paraTodos},
	{"iniciar sesión", http.MethodPost, "/api/sesiones", fija("/api/sesiones"),
		cuerpoFijo(map[string]string{"correo": "admin@dev.local", "contrasena": "admin-dev-local"}), paraTodos},
	{"token de prueba", http.MethodPost, "/api/dev/tokens", fija("/api/dev/tokens"),
		cuerpoFijo(map[string]any{"roles": []string{"operador"}}), paraTodos},
	{"sesión actual", http.MethodGet, "/api/sesiones/actual", fija("/api/sesiones/actual"), nil, conSesion},
	{"cerrar sesión", http.MethodDelete, "/api/sesiones/actual", fija("/api/sesiones/actual"), nil, conSesion},
	{"renovar sesión", http.MethodPost, "/api/sesiones/actual/renovacion",
		fija("/api/sesiones/actual/renovacion"), nil, conSesion},
	{"cambiar contraseña", http.MethodPut, "/api/sesiones/actual/contrasena",
		fija("/api/sesiones/actual/contrasena"), func(r rolPrueba) any {
			return map[string]string{"contrasena_actual": contrasenaSeed[r], "contrasena_nueva": "otra-clave-larga"}
		}, conSesion},
}
