package api

import (
	"net/http"
	"slices"
	"testing"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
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
	// conCredencial llama con la credencial de servicio del gestor-documental (srv_...)
	conCredencial rolPrueba = "credencial de servicio"
)

var rolesMatriz = []rolPrueba{comoAdministrador, comoOperadorSeed, comoUsuarioSeed, sinToken, conCredencial}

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
		conCredencial:     "cualquiera",
	}
	rutaPropia = map[rolPrueba]string{
		comoAdministrador: rutaAdmin,
		comoOperadorSeed:  rutaOperador,
		comoUsuarioSeed:   rutaUsuario,
		sinToken:          rutaAdmin,
		conCredencial:     rutaAdmin,
	}
	// rutaAjena es la de un usuario distinto al que llama
	rutaAjena = map[rolPrueba]string{
		comoAdministrador: rutaOperador,
		comoOperadorSeed:  rutaUsuario,
		comoUsuarioSeed:   rutaAdmin,
		sinToken:          rutaOperador,
		conCredencial:     rutaOperador,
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

// Respuestas esperadas según lo que exige cada operación. Una credencial de servicio no es una
// sesión: en las operaciones con JWT responde 401
var (
	paraTodos = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: permitido, sinToken: permitido,
		conCredencial: permitido,
	}
	conSesion = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: permitido, sinToken: sinSesion,
		conCredencial: sinSesion,
	}
	// soloAdministrador: usuarios:administrar, roles:administrar y productos:administrar son del administrador
	soloAdministrador = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: prohibido, comoUsuarioSeed: prohibido, sinToken: sinSesion,
		conCredencial: sinSesion,
	}
	// perfiles:operar lo tienen el administrador y el operador
	conPerfilesOperar = map[rolPrueba]acceso{
		comoAdministrador: permitido, comoOperadorSeed: permitido, comoUsuarioSeed: prohibido, sinToken: sinSesion,
		conCredencial: sinSesion,
	}
	// soloSuServicio: x-permiso servicio sobre el servicio de la credencial. Un JWT responde 401
	soloSuServicio = map[rolPrueba]acceso{
		comoAdministrador: sinSesion, comoOperadorSeed: sinSesion, comoUsuarioSeed: sinSesion, sinToken: sinSesion,
		conCredencial: permitido,
	}
	// otroServicio: x-permiso servicio sobre un servicio que no es el de la credencial
	otroServicio = map[rolPrueba]acceso{
		comoAdministrador: sinSesion, comoOperadorSeed: sinSesion, comoUsuarioSeed: sinSesion, sinToken: sinSesion,
		conCredencial: prohibido,
	}
)

func fija(ruta string) func(rolPrueba) string { return func(rolPrueba) string { return ruta } }

func cuerpoFijo(cuerpo any) func(rolPrueba) any { return func(rolPrueba) any { return cuerpo } }

// matrizAcceso junta las filas de cada recurso. Cada recurso tiene su archivo
// acceso_<recurso>_test.go, así quienes agregan rutas en paralelo no tocan las mismas líneas
var matrizAcceso = slices.Concat(filasSalud, filasSesiones, filasUsuarios, filasRoles, filasPerfiles,
	filasProductos, filasServicios, filasCatalogos)

var filasSalud = []filaAcceso{
	{"healthz", http.MethodGet, "/healthz", fija("/healthz"), nil, paraTodos},
	{"readyz", http.MethodGet, "/readyz", fija("/readyz"), nil, paraTodos},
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
				switch rol {
				case sinToken:
				case conCredencial:
					p.token = simulado.CredencialGestorDocumental
				default:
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
