package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

const idRolOperador = "22222222-2222-4222-8222-222222222222"

// Recorre el contrato operación por operación, con los casos de error de cada una, como
// los usaría otro servicio o el frontend
func TestRecorridoDelContrato(t *testing.T) {
	rep := nuevoReporte("recorrido",
		"Recorrido del contrato",
		"Cada operación del contrato con sus respuestas esperadas, incluidos los rechazos.")
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	ana, beto := recorrerUsuarios(t, rep, admin)
	recorrerRoles(t, rep, admin, ana)
	recorrerPerfiles(t, rep, admin, ana)
	recorrerSesion(t, rep, admin, beto)

	rep.comparar(t)
}

func recorrerUsuarios(t *testing.T, rep *reporte, admin *cliente) (ana, beto usuario) {
	t.Helper()
	rep.seccion("Usuarios")
	alta := func(correo, contrasena string, roles ...string) respuesta {
		cuerpo := map[string]any{"correo": correo, "contrasena": contrasena}
		if len(roles) > 0 {
			cuerpo["roles"] = roles
		}
		return admin.llamar(t, http.MethodPost, "/api/usuarios", cuerpo)
	}
	r := alta("ana@recorrido.cl", "clave-de-ana-1", idRolOperador)
	rep.paso("crear ana@recorrido.cl con el rol operador", r)
	ana = leer[usuario](t, r)
	rep.dato("roles de ana", nombresDeRoles(ana.Roles))
	r = alta("beto@recorrido.cl", "clave-de-beto-1")
	rep.paso("crear beto@recorrido.cl sin roles", r)
	beto = leer[usuario](t, r)
	rep.paso("crear ANA@Recorrido.cl (correo repetido)", alta("ANA@Recorrido.cl", "clave-de-ana-1"))
	rep.paso("crear con un correo inválido", alta("no-es-un-correo", "clave-valida-1"))
	rep.paso("crear con una contraseña de 7 caracteres", alta("corta@recorrido.cl", "1234567"))
	rep.paso("crear con un rol que no existe", alta("sinrol@recorrido.cl", "clave-valida-1", idInexistente))

	l := admin.llamar(t, http.MethodGet, "/api/usuarios?correo=RECORRIDO", nil)
	rep.paso("listar filtrando por correo (sin distinguir mayúsculas)", l)
	lista := leer[listaUsuarios](t, l)
	rep.dato("correos", correos(lista.Datos))
	l = admin.llamar(t, http.MethodGet, "/api/usuarios?correo=recorrido&limite=1&pagina=2", nil)
	rep.paso("listar la página 2 de a 1", l)
	lista = leer[listaUsuarios](t, l)
	rep.dato("correos", correos(lista.Datos))
	rep.dato("página, límite, total y páginas", []int{lista.Paginacion.Pagina, lista.Paginacion.Limite, lista.Paginacion.Total, lista.Paginacion.TotalPaginas})
	rep.paso("listar con un estado desconocido", admin.llamar(t, http.MethodGet, "/api/usuarios?estado=borrado", nil))
	rep.paso("listar con un límite sobre 100", admin.llamar(t, http.MethodGet, "/api/usuarios?limite=101", nil))
	l = admin.llamar(t, http.MethodGet, "/api/usuarios?correo=%25", nil)
	rep.paso("listar filtrando por % (texto literal, no comodín)", l)
	rep.dato("total", leer[listaUsuarios](t, l).Paginacion.Total)
	rep.paso("listar filtrando por un byte nulo", admin.llamar(t, http.MethodGet, "/api/usuarios?correo=%00", nil))

	rep.paso("ver a ana", admin.llamar(t, http.MethodGet, "/api/usuarios/"+ana.ID, nil))
	rep.paso("ver un usuario que no existe", admin.llamar(t, http.MethodGet, "/api/usuarios/"+idInexistente, nil))
	rep.paso("ver con un id que no es UUID", admin.llamar(t, http.MethodGet, "/api/usuarios/no-es-uuid", nil))

	editar := func(id string, cambios map[string]any) respuesta {
		return admin.llamar(t, http.MethodPatch, "/api/usuarios/"+id, cambios)
	}
	r = editar(beto.ID, map[string]any{"correo": "Roberto@Recorrido.cl"})
	rep.paso("cambiar el correo de beto", r)
	rep.dato("correo guardado", leer[usuario](t, r).Correo)
	rep.paso("cambiar el correo de beto al de ana", editar(beto.ID, map[string]any{"correo": "ana@recorrido.cl"}))
	rep.paso("bloquear a beto", editar(beto.ID, map[string]any{"estado": "bloqueado"}))
	lista = leer[listaUsuarios](t, admin.llamar(t, http.MethodGet, "/api/usuarios?estado=bloqueado&correo=recorrido", nil))
	rep.dato("bloqueados", correos(lista.Datos))
	rep.paso("reactivar a beto", editar(beto.ID, map[string]any{"estado": "activo"}))
	rep.paso("editar sin campos", editar(beto.ID, map[string]any{}))
	rep.paso("editar un usuario que no existe", editar(idInexistente, map[string]any{"estado": "activo"}))
	rep.paso("bloquear al único administrador activo", editar(idAdminSeed, map[string]any{"estado": "bloqueado"}))
	rep.paso("desactivar al único administrador activo", admin.llamar(t, http.MethodDelete, "/api/usuarios/"+idAdminSeed, nil))
	rep.paso("quitarle el rol al único administrador activo", admin.llamar(t, http.MethodPut, "/api/usuarios/"+idAdminSeed+"/roles", map[string]any{"roles": []string{}}))
	rep.paso("desactivar un usuario que no existe", admin.llamar(t, http.MethodDelete, "/api/usuarios/"+idInexistente, nil))
	return ana, beto
}

func recorrerRoles(t *testing.T, rep *reporte, admin *cliente, ana usuario) {
	t.Helper()
	rep.seccion("Roles y permisos")
	r := admin.llamar(t, http.MethodGet, "/api/permisos", nil)
	rep.paso("catálogo de permisos", r)
	catalogo := leer[struct {
		Datos []struct {
			Codigo string `json:"codigo"`
		} `json:"datos"`
	}](t, r)
	codigos := []string{}
	for _, p := range catalogo.Datos {
		codigos = append(codigos, p.Codigo)
	}
	rep.dato("permisos propios", lista(codigos))

	r = admin.llamar(t, http.MethodGet, "/api/roles", nil)
	rep.paso("listar roles", r)
	seed := []string{}
	for _, x := range leer[struct {
		Datos []rol `json:"datos"`
	}](t, r).Datos {
		if slices.Contains([]string{"administrador", "operador", "usuario"}, x.Nombre) {
			seed = append(seed, x.Nombre+" "+lista(x.Permisos))
		}
	}
	rep.dato("roles del seed", strings.Join(seed, "; "))

	crear := func(nombre string, permisos ...string) respuesta {
		if permisos == nil {
			permisos = []string{}
		}
		return admin.llamar(t, http.MethodPost, "/api/roles", map[string]any{"nombre": nombre, "descripcion": "Del recorrido", "permisos": permisos})
	}
	r = crear("auditor_recorrido", "informes:consultar", "informes:exportar")
	rep.paso("crear auditor_recorrido", r)
	auditor := leer[rol](t, r)
	rep.dato("permisos", lista(auditor.Permisos))
	rep.paso("crear auditor_recorrido otra vez", crear("auditor_recorrido"))
	rep.paso("crear con un nombre en mayúsculas", crear("Auditor"))
	rep.paso("crear con un permiso sin formato", crear("mal_permiso", "sin-formato"))
	rep.paso("crear con un byte nulo en la descripción", admin.llamar(t, http.MethodPost, "/api/roles",
		map[string]any{"nombre": "nulo_recorrido", "descripcion": "a\x00b", "permisos": []string{}}))

	rep.paso("ver auditor_recorrido", admin.llamar(t, http.MethodGet, "/api/roles/"+auditor.ID, nil))
	rep.paso("ver un rol que no existe", admin.llamar(t, http.MethodGet, "/api/roles/"+idInexistente, nil))

	editar := func(id string, cambios map[string]any) respuesta {
		return admin.llamar(t, http.MethodPatch, "/api/roles/"+id, cambios)
	}
	r = editar(auditor.ID, map[string]any{"descripcion": "Revisa informes", "permisos": []string{"informes:consultar"}})
	rep.paso("cambiar la descripción y los permisos", r)
	rep.dato("permisos", lista(leer[rol](t, r).Permisos))
	rep.paso("editar solo la descripción", editar(auditor.ID, map[string]any{"descripcion": "Otra"}))
	rep.paso("editar sin campos", editar(auditor.ID, map[string]any{}))
	rep.paso("editar un rol que no existe", editar(idInexistente, map[string]any{"descripcion": "x"}))
	rep.paso("editar el rol administrador", editar(idRolAdministrador, map[string]any{"descripcion": "x"}))
	rep.paso("eliminar el rol administrador", admin.llamar(t, http.MethodDelete, "/api/roles/"+idRolAdministrador, nil))

	rep.seccion("Asignación de roles")
	asignar := func(id string, roles ...string) respuesta {
		if roles == nil {
			roles = []string{}
		}
		return admin.llamar(t, http.MethodPut, "/api/usuarios/"+id+"/roles", map[string]any{"roles": roles})
	}
	r = asignar(ana.ID, idRolOperador, auditor.ID)
	rep.paso("asignar operador y auditor_recorrido a ana", r)
	r = admin.llamar(t, http.MethodGet, "/api/usuarios/"+ana.ID+"/roles", nil)
	rep.paso("ver los roles de ana", r)
	rep.dato("roles de ana", nombresDeRoles(leer[struct {
		Roles []rolResumen `json:"roles"`
	}](t, r).Roles))
	rep.paso("asignar un rol que no existe", asignar(ana.ID, idInexistente))
	rep.paso("asignar roles a un usuario que no existe", asignar(idInexistente, idRolOperador))
	rep.paso("ver los roles de un usuario que no existe", admin.llamar(t, http.MethodGet, "/api/usuarios/"+idInexistente+"/roles", nil))
	rep.paso("eliminar auditor_recorrido mientras ana lo tiene", admin.llamar(t, http.MethodDelete, "/api/roles/"+auditor.ID, nil))
	rep.paso("dejar a ana solo con operador", asignar(ana.ID, idRolOperador))
	rep.paso("eliminar auditor_recorrido", admin.llamar(t, http.MethodDelete, "/api/roles/"+auditor.ID, nil))
	rep.paso("ver el rol eliminado", admin.llamar(t, http.MethodGet, "/api/roles/"+auditor.ID, nil))
	rep.paso("eliminarlo otra vez", admin.llamar(t, http.MethodDelete, "/api/roles/"+auditor.ID, nil))
}

func recorrerPerfiles(t *testing.T, rep *reporte, admin *cliente, ana usuario) {
	t.Helper()
	rep.seccion("Perfiles")
	ruta := "/api/usuarios/" + ana.ID + "/perfil"
	rep.paso("ver el perfil de ana, que todavía no tiene", admin.llamar(t, http.MethodGet, ruta, nil))
	r := admin.llamar(t, http.MethodPut, ruta, map[string]any{
		"nombre": "Ana", "apellido": "Pérez", "telefono": "+56912345678",
		"foto_url": "https://ejemplo.cl/ana.jpg", "atributos": map[string]any{"estatura_cm": 172},
	})
	rep.paso("guardar el perfil de ana", r)
	r = admin.llamar(t, http.MethodGet, ruta, nil)
	rep.paso("ver el perfil de ana", r)
	p := leer[perfil](t, r)
	rep.dato("nombre, apellido y atributos", strings.Join([]string{p.Nombre, p.Apellido, lista(claves(p.Atributos))}, " · "))
	rep.paso("guardar con un teléfono inválido", admin.llamar(t, http.MethodPut, ruta, map[string]any{"nombre": "Ana", "apellido": "Pérez", "telefono": "123"}))
	rep.paso("guardar sin apellido", admin.llamar(t, http.MethodPut, ruta, map[string]any{"nombre": "Ana"}))
	rep.paso("guardar con un byte nulo en el nombre", admin.llamar(t, http.MethodPut, ruta, map[string]any{"nombre": "A\x00na", "apellido": "Pérez"}))
	rep.paso("guardar con un carácter nulo en los atributos", admin.llamar(t, http.MethodPut, ruta, map[string]any{"nombre": "Ana", "apellido": "Pérez", "atributos": map[string]any{"nota": "a\x00b"}}))
	rep.paso("guardar el perfil de un usuario que no existe", admin.llamar(t, http.MethodPut, "/api/usuarios/"+idInexistente+"/perfil", map[string]any{"nombre": "X", "apellido": "Y"}))
	rep.paso("ver el perfil de un usuario que no existe", admin.llamar(t, http.MethodGet, "/api/usuarios/"+idInexistente+"/perfil", nil))

	// usuario@dev.local no tiene permisos: solo ve y edita su propio perfil
	sinPermisos := sesionDe(t, correoUsuario, contrasenaUsuario)
	propio := leer[usuarioActual](t, sinPermisos.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	rutaPropia := "/api/usuarios/" + propio.ID + "/perfil"
	rep.paso("usuario@dev.local ve su propio perfil", sinPermisos.llamar(t, http.MethodGet, rutaPropia, nil))
	rep.paso("usuario@dev.local edita su propio perfil", sinPermisos.llamar(t, http.MethodPut, rutaPropia, map[string]any{"nombre": "Usuario", "apellido": "Final"}))
	rep.paso("usuario@dev.local ve el perfil de ana", sinPermisos.llamar(t, http.MethodGet, ruta, nil))
	rep.paso("usuario@dev.local edita el perfil de ana", sinPermisos.llamar(t, http.MethodPut, ruta, map[string]any{"nombre": "X", "apellido": "Y"}))
	operador := sesionDe(t, correoOperador, contrasenaOperador)
	rep.paso("operador@dev.local (perfiles:operar) ve el perfil de ana", operador.llamar(t, http.MethodGet, ruta, nil))
}

func recorrerSesion(t *testing.T, rep *reporte, admin *cliente, beto usuario) {
	t.Helper()
	rep.seccion("Sesión, renovación y contraseña")
	cuenta := nuevoCliente()
	rep.paso("login de roberto@recorrido.cl", cuenta.iniciarSesion(t, "roberto@recorrido.cl", "clave-de-beto-1"))
	r := cuenta.llamar(t, http.MethodPost, "/api/sesiones/actual/renovacion", nil)
	rep.paso("renovar la sesión", r)
	// No se compara con el token anterior: emitidos en el mismo segundo pueden ser iguales
	rep.dato("la renovación fija la cookie de sesión", r.cookieSesion() != nil && r.cookieSesion().Value != "")
	rep.paso("la sesión renovada sirve", cuenta.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))

	cambiar := func(actual, nueva string) respuesta {
		return cuenta.llamar(t, http.MethodPut, "/api/sesiones/actual/contrasena", map[string]string{"contrasena_actual": actual, "contrasena_nueva": nueva})
	}
	rep.paso("cambiar la contraseña con una nueva de 7 caracteres", cambiar("clave-de-beto-1", "1234567"))
	rep.paso("cambiar la contraseña con una actual incorrecta", cambiar("no-es-la-actual", "clave-nueva-de-beto"))
	rep.paso("cambiar la contraseña", cambiar("clave-de-beto-1", "clave-nueva-de-beto"))
	rep.paso("login con la contraseña nueva", nuevoCliente().iniciarSesion(t, "roberto@recorrido.cl", "clave-nueva-de-beto"))
	rep.paso("login con la contraseña anterior", nuevoCliente().iniciarSesion(t, "roberto@recorrido.cl", "clave-de-beto-1"))
	rep.paso("renovar sin sesión", nuevoCliente().llamar(t, http.MethodPost, "/api/sesiones/actual/renovacion", nil))

	// Renovar después de un bloqueo: hoy emite otro token igual (MF-27, la renovación real
	// del Hito 2 vuelve a leer el estado y los roles)
	bloqueo := admin.llamar(t, http.MethodPatch, "/api/usuarios/"+beto.ID, map[string]any{"estado": "bloqueado"})
	rep.paso("bloquear a roberto con su sesión abierta", bloqueo)
	rep.paso("roberto renueva su sesión", cuenta.llamar(t, http.MethodPost, "/api/sesiones/actual/renovacion", nil))

	rep.seccion("Salud y JWKS")
	rep.paso("GET /healthz", admin.llamar(t, http.MethodGet, "/healthz", nil))
	rep.paso("GET /readyz", admin.llamar(t, http.MethodGet, "/readyz", nil))
	rep.paso("GET /api/docs (se publica en test)", admin.llamar(t, http.MethodGet, "/api/docs", nil))
	j := nuevoCliente().llamar(t, http.MethodGet, "/.well-known/jwks.json", nil)
	rep.paso("GET /.well-known/jwks.json sin sesión", j)
	rep.dato("Cache-Control", j.cabeceras.Get("Cache-Control"))
	jwks := leer[struct {
		Keys []struct {
			Kty, Use, Alg string
		} `json:"keys"`
	}](t, j)
	for _, k := range jwks.Keys {
		rep.dato("llave", k.Kty+" "+k.Use+" "+k.Alg)
	}
}

func claves(m map[string]any) []string {
	resultado := make([]string, 0, len(m))
	for k := range m {
		resultado = append(resultado, k)
	}
	return resultado
}
