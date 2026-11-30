package api

import (
	"net/http"
	"testing"
)

// Matriz de acceso por rol, para cada operación del contrato y cada rol dice si
// la autorización la deja pasar
type acceso int

const (
	permitido acceso = iota // pasa la autorización: cualquier estado salvo 401 y 403
	sinSesion               // 401: falta el token
	prohibido               // 403: hay token, pero falta el permiso
)

// rolPrueba es quien hace la llamada
type rolPrueba string

const (
	comoAdministrador rolPrueba = "administrador"
	comoOperadorSeed  rolPrueba = "operador"
	comoUsuarioSeed   rolPrueba = "usuario"
	sinToken          rolPrueba = "sin token"
)

var rolesMatriz = []rolPrueba{comoAdministrador, comoOperadorSeed, comoUsuarioSeed, sinToken}

// Contraseñas y rutas de cada usuario seed (docs/jwt-de-prueba.md)
var (
	correoSeed = map[rolPrueba]string{
		comoAdministrador: "admin@dev.local",
		comoOperadorSeed:  "operador@dev.local",
		comoUsuarioSeed:   "usuario@dev.local",
	}
	contrasenaSeed = map[rolPrueba]string{
		comoAdministrador: "admin-dev-local",
		comoOperadorSeed:  "operador-dev-local",
		comoUsuarioSeed:   "usuario-dev-local",
		sinToken:          "cualquiera",
	}
	rutaPropia = map[rolPrueba]string{
		comoAdministrador: rutaAdmin,
		comoOperadorSeed:  rutaOperador,
		comoUsuarioSeed:   rutaUsuario,
		sinToken:          rutaAdmin,
	}
	// rutaAjena es la de un usuario distinto al que llama
	rutaAjena = map[rolPrueba]string{
		comoAdministrador: rutaOperador,
		comoOperadorSeed:  rutaUsuario,
		comoUsuarioSeed:   rutaAdmin,
		sinToken:          rutaOperador,
	}
)

// filaAcceso es una operación con la respuesta esperada para cada rol
type filaAcceso struct {
	nombre    string // descripción corta para el nombre de la subprueba
	metodo    string
	operacion string                 // ruta tal como aparece en el contrato, con {id}
	ruta      func(rolPrueba) string // ruta concreta que se llama
	cuerpo    func(rolPrueba) any    // nil si la operación no lleva body
	esperado  map[rolPrueba]acceso
}

// Respuestas esperadas según lo que exige cada operación
var (
	paraTodos = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: permitido, sinToken: permitido,
	}
	conSesion = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: permitido, sinToken: sinSesion,
	}
	soloAdministrador = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: prohibido, comoUsuarioSeed: prohibido, sinToken: sinSesion,
	}
	// perfiles:operar lo tienen el administrador y el operador
	conPerfilesOperar = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: prohibido, sinToken: sinSesion,
	}
)

func fija(ruta string) func(rolPrueba) string { return func(rolPrueba) string { return ruta } }

func cuerpoFijo(cuerpo any) func(rolPrueba) any { return func(rolPrueba) any { return cuerpo } }

var matrizAcceso = []filaAcceso{
	// Públicas
	{"healthz", http.MethodGet, "/healthz", fija("/healthz"), nil, paraTodos},
	{"readyz", http.MethodGet, "/readyz", fija("/readyz"), nil, paraTodos},
	{"jwks", http.MethodGet, "/.well-known/jwks.json", fija("/.well-known/jwks.json"), nil, paraTodos},
	{"iniciar sesión", http.MethodPost, "/api/sesiones", fija("/api/sesiones"),
		cuerpoFijo(map[string]string{"correo": "admin@dev.local", "contrasena": "admin-dev-local"}), paraTodos},
	{"token de prueba", http.MethodPost, "/api/dev/tokens", fija("/api/dev/tokens"),
		cuerpoFijo(map[string]any{"roles": []string{"operador"}}), paraTodos},

	// Cualquier sesión válida
	{"sesión actual", http.MethodGet, "/api/sesiones/actual", fija("/api/sesiones/actual"), nil, conSesion},
	{"cerrar sesión", http.MethodDelete, "/api/sesiones/actual", fija("/api/sesiones/actual"), nil, conSesion},
	{"renovar sesión", http.MethodPost, "/api/sesiones/actual/renovacion",
		fija("/api/sesiones/actual/renovacion"), nil, conSesion},
	{"cambiar contraseña", http.MethodPut, "/api/sesiones/actual/contrasena",
		fija("/api/sesiones/actual/contrasena"), func(r rolPrueba) any {
			return map[string]string{"contrasena_actual": contrasenaSeed[r], "contrasena_nueva": "otra-clave-larga"}
		}, conSesion},
	{"listar permisos", http.MethodGet, "/api/permisos", fija("/api/permisos"), nil, conSesion},

	// usuarios:administrar
	{"listar usuarios", http.MethodGet, "/api/usuarios", fija("/api/usuarios"), nil, soloAdministrador},
	{"crear usuario", http.MethodPost, "/api/usuarios", fija("/api/usuarios"),
		cuerpoFijo(map[string]string{"correo": "nueva@ejemplo.cl", "contrasena": "una-clave-segura"}), soloAdministrador},
	{"obtener usuario", http.MethodGet, "/api/usuarios/{id}", fija(rutaOperador), nil, soloAdministrador},
	{"actualizar usuario", http.MethodPatch, "/api/usuarios/{id}", fija(rutaOperador),
		cuerpoFijo(map[string]string{"estado": "bloqueado"}), soloAdministrador},
	{"desactivar usuario", http.MethodDelete, "/api/usuarios/{id}", fija(rutaOperador), nil, soloAdministrador},

	// roles:administrar
	{"roles de un usuario", http.MethodGet, "/api/usuarios/{id}/roles", fija(rutaOperador + "/roles"), nil, soloAdministrador},
	{"asignar roles", http.MethodPut, "/api/usuarios/{id}/roles", fija(rutaOperador + "/roles"),
		cuerpoFijo(map[string]any{"roles": []string{idRolUsuario}}), soloAdministrador},
	{"listar roles", http.MethodGet, "/api/roles", fija("/api/roles"), nil, soloAdministrador},
	{"crear rol", http.MethodPost, "/api/roles", fija("/api/roles"),
		cuerpoFijo(map[string]any{"nombre": "recepcionista", "permisos": []string{"reservas:operar"}}), soloAdministrador},
	{"obtener rol", http.MethodGet, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario), nil, soloAdministrador},
	{"actualizar rol", http.MethodPatch, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario),
		cuerpoFijo(map[string]string{"descripcion": "Otra descripción"}), soloAdministrador},
	{"eliminar rol", http.MethodDelete, "/api/roles/{id}", fija("/api/roles/" + idRolUsuario), nil, soloAdministrador},

	// perfiles:operar, o el propio usuario sobre su perfil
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

func TestMatrizDeAccesoPorRol(t *testing.T) {
	for _, fila := range matrizAcceso {
		for _, rol := range rolesMatriz {
			esperado, ok := fila.esperado[rol]
			if !ok {
				t.Fatalf("%s: falta la respuesta esperada para %q", fila.nombre, rol)
			}
			t.Run(fila.nombre+"/"+string(rol), func(t *testing.T) {
				// Un servidor nuevo por caso: así un DELETE o un PATCH no afecta al siguiente
				s := nuevoServidorPrueba(t, opcionesServidor{registrarDev: true})
				p := peticion{metodo: fila.metodo, ruta: fila.ruta(rol)}
				if fila.cuerpo != nil {
					p.cuerpo = fila.cuerpo(rol)
				}
				if rol != sinToken {
					p.cookie = s.iniciarSesion(correoSeed[rol], contrasenaSeed[rol])
				}
				r := s.llamar(p)

				switch esperado {
				case permitido:
					if r.Code == http.StatusUnauthorized || r.Code == http.StatusForbidden {
						t.Fatalf("%s %s como %s: la autorización no debía bloquear, llegó %d: %s",
							fila.metodo, p.ruta, rol, r.Code, r.Body.String())
					}
				case sinSesion:
					r.esperar(http.StatusUnauthorized)
				case prohibido:
					r.esperar(http.StatusForbidden)
				}
			})
		}
	}
}

// Si alguien agrega una operación al contrato y no la pone en la matriz, esta prueba falla
// También falla si la matriz nombra una operación que ya no existe
func TestMatrizCubreTodasLasOperaciones(t *testing.T) {
	_, api := NuevoServidor(Dependencias{PublicarDocs: true, RegistrarDev: true})

	enContrato := map[string]bool{}
	for ruta, item := range api.OpenAPI().Paths {
		metodos := map[string]bool{
			http.MethodGet: item.Get != nil, http.MethodPost: item.Post != nil, http.MethodPut: item.Put != nil,
			http.MethodPatch: item.Patch != nil, http.MethodDelete: item.Delete != nil,
		}
		for metodo, existe := range metodos {
			if existe {
				enContrato[metodo+" "+ruta] = true
			}
		}
	}

	enMatriz := map[string]bool{}
	for _, fila := range matrizAcceso {
		enMatriz[fila.metodo+" "+fila.operacion] = true
	}

	for operacion := range enContrato {
		if !enMatriz[operacion] {
			t.Errorf("%s está en el contrato pero no en la matriz de acceso", operacion)
		}
	}
	for operacion := range enMatriz {
		if !enContrato[operacion] {
			t.Errorf("%s está en la matriz de acceso pero no en el contrato", operacion)
		}
	}
}
