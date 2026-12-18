package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/simulado"
)

// Pruebas de las rutas del contrato 0.3.0 sobre el simulador: códigos de estado, formas de las
// respuestas y mensajes de formato. La lógica real y sus pruebas llegan en M2, M3 y M4

// mensajeError devuelve el primer mensaje de errors[] de un problem+json, o el detail si no hay
func mensajeError(r respuesta) string {
	r.t.Helper()
	cuerpo := r.json()
	if errores, ok := cuerpo["errors"].([]any); ok && len(errores) > 0 {
		return errores[0].(map[string]any)["message"].(string)
	}
	detalle, _ := cuerpo["detail"].(string)
	return detalle
}

func esperarMensaje(t *testing.T, r respuesta, estado int, contiene string) {
	t.Helper()
	r.esperar(estado)
	if m := mensajeError(r); !strings.Contains(m, contiene) {
		t.Fatalf("el mensaje %q no contiene %q", m, contiene)
	}
}

func TestProductos(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	llamar := func(metodo, ruta string, cuerpo any) respuesta {
		return s.llamar(peticion{metodo: metodo, ruta: ruta, cookie: admin, cuerpo: cuerpo})
	}

	lista := llamar(http.MethodGet, "/api/productos", nil).esperar(http.StatusOK).json()
	if len(lista["datos"].([]any)) != 2 {
		t.Fatalf("productos inesperados: %v", lista)
	}

	creado := llamar(http.MethodPost, "/api/productos", map[string]any{
		"codigo": "reservas_salas", "nombre": "Reservas de salas", "servicios": []string{"gestor-documental"},
	}).esperar(http.StatusCreated).json()
	if creado["codigo"] != "reservas_salas" || len(creado["servicios"].([]any)) != 1 {
		t.Fatalf("producto inesperado: %v", creado)
	}
	llamar(http.MethodPost, "/api/productos", map[string]any{"codigo": "gestor_documental", "nombre": "Otro"}).
		esperar(http.StatusConflict)
	esperarMensaje(t, llamar(http.MethodPost, "/api/productos", map[string]any{"codigo": "x", "nombre": "X", "servicios": []string{"no-existe"}}),
		http.StatusUnprocessableEntity, "guion bajo")
	esperarMensaje(t, llamar(http.MethodPost, "/api/productos", map[string]any{"codigo": "nuevo_producto", "nombre": "X", "servicios": []string{"no-existe"}}),
		http.StatusUnprocessableEntity, "El servicio no-existe no existe")

	llamar(http.MethodGet, rutaGestor, nil).esperar(http.StatusOK)
	llamar(http.MethodGet, "/api/productos/no_existe", nil).esperar(http.StatusNotFound)
	// Un código de servicio en el lugar de uno de producto: el mensaje explica el formato con un ejemplo
	esperarMensaje(t, llamar(http.MethodGet, "/api/productos/gestor-documental", nil), http.StatusUnprocessableEntity,
		"El código de producto usa minúsculas, números y guion bajo, de 3 a 40 caracteres: gestor_documental")

	editado := llamar(http.MethodPatch, rutaGestor, map[string]string{"nombre": "Documentos"}).esperar(http.StatusOK).json()
	if editado["nombre"] != "Documentos" {
		t.Fatalf("producto inesperado: %v", editado)
	}
	llamar(http.MethodPatch, "/api/productos/por_defecto", map[string]string{"descripcion": "x"}).esperar(http.StatusConflict)
	llamar(http.MethodPatch, rutaGestor, map[string]string{}).esperar(http.StatusUnprocessableEntity)

	llamar(http.MethodDelete, rutaGestor, nil).esperar(http.StatusConflict)
	llamar(http.MethodDelete, "/api/productos/por_defecto", nil).esperar(http.StatusConflict)
	llamar(http.MethodDelete, "/api/productos/no_existe", nil).esperar(http.StatusNotFound)

	servicios := llamar(http.MethodGet, rutaGestor+"/servicios", nil).esperar(http.StatusOK).json()
	if len(servicios["servicios"].([]any)) != 1 {
		t.Fatalf("servicios inesperados: %v", servicios)
	}
	llamar(http.MethodPut, rutaGestor+"/servicios", map[string]any{"servicios": []string{"gestor-documental", "usuarios-roles"}}).
		esperar(http.StatusOK)
	// Los roles del producto usan permisos del gestor-documental: no se puede quitar
	llamar(http.MethodPut, rutaGestor+"/servicios", map[string]any{"servicios": []string{}}).esperar(http.StatusConflict)
	llamar(http.MethodPut, "/api/productos/por_defecto/servicios", map[string]any{"servicios": []string{}}).esperar(http.StatusConflict)
	llamar(http.MethodPut, rutaGestor+"/servicios", map[string]any{"servicios": []string{"no-existe"}}).
		esperar(http.StatusUnprocessableEntity)
	llamar(http.MethodGet, "/api/productos/no_existe/servicios", nil).esperar(http.StatusNotFound)
	llamar(http.MethodPut, "/api/productos/no_existe/servicios", map[string]any{"servicios": []string{}}).esperar(http.StatusNotFound)
}

func TestServiciosYCredenciales(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	llamar := func(metodo, ruta string, cuerpo any) respuesta {
		return s.llamar(peticion{metodo: metodo, ruta: ruta, cookie: admin, cuerpo: cuerpo})
	}

	lista := llamar(http.MethodGet, "/api/servicios", nil).esperar(http.StatusOK).json()
	if len(lista["datos"].([]any)) != 2 {
		t.Fatalf("servicios inesperados: %v", lista)
	}
	creado := llamar(http.MethodPost, "/api/servicios", map[string]string{"codigo": "reservas", "nombre": "Reservas"}).
		esperar(http.StatusCreated).json()
	if creado["permisos_activos"] != 0.0 || creado["catalogo_actualizado_en"] != nil {
		t.Fatalf("un servicio nuevo no tiene catálogo: %v", creado)
	}
	llamar(http.MethodPost, "/api/servicios", map[string]string{"codigo": "gestor-documental", "nombre": "Otro"}).
		esperar(http.StatusConflict)
	// Un código de producto en el lugar de uno de servicio
	esperarMensaje(t, llamar(http.MethodPost, "/api/servicios", map[string]string{"codigo": "gestor_documental", "nombre": "X"}),
		http.StatusUnprocessableEntity, "El código de servicio usa minúsculas, números y guiones, de 3 a 40 caracteres: gestor-documental")

	gestor := llamar(http.MethodGet, rutaServicioGestor, nil).esperar(http.StatusOK).json()
	if gestor["permisos_activos"] != 2.0 {
		t.Fatalf("el permiso retirado no cuenta: %v", gestor)
	}
	llamar(http.MethodGet, "/api/servicios/no-existe", nil).esperar(http.StatusNotFound)

	credenciales := llamar(http.MethodGet, rutaServicioGestor+"/credenciales", nil).esperar(http.StatusOK).json()
	primera := credenciales["datos"].([]any)[0].(map[string]any)
	if primera["prefijo"] != "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3" || primera["secreto"] != nil {
		t.Fatalf("la lista no muestra secretos: %v", primera)
	}
	vacia := llamar(http.MethodGet, "/api/servicios/usuarios-roles/credenciales", nil).esperar(http.StatusOK).json()
	if len(vacia["datos"].([]any)) != 0 {
		t.Fatalf("credenciales inesperadas: %v", vacia)
	}
	llamar(http.MethodGet, "/api/servicios/no-existe/credenciales", nil).esperar(http.StatusNotFound)

	emitida := llamar(http.MethodPost, rutaServicioGestor+"/credenciales", map[string]string{"descripcion": "CI"}).
		esperar(http.StatusCreated).json()
	secreto, _ := emitida["secreto"].(string)
	if !strings.HasPrefix(secreto, emitida["prefijo"].(string)+"_") {
		t.Fatalf("el secreto debe empezar con el prefijo: %v", emitida)
	}
	llamar(http.MethodPost, "/api/servicios/no-existe/credenciales", map[string]string{}).esperar(http.StatusNotFound)

	llamar(http.MethodDelete, rutaServicioGestor+"/credenciales/"+simulado.IDCredencialGestorDocumental.String(), nil).
		esperar(http.StatusNoContent)
	llamar(http.MethodDelete, rutaServicioGestor+"/credenciales/"+ejemploIDUsuario, nil).esperar(http.StatusNotFound)
	llamar(http.MethodDelete, "/api/servicios/no-existe/credenciales/"+ejemploIDUsuario, nil).esperar(http.StatusNotFound)
}

func TestRegistroDelCatalogo(t *testing.T) {
	s := nuevoServidorPrueba(t)
	const ruta = "/api/catalogos/gestor-documental"
	registrar := func(cuerpo any, header map[string]string) respuesta {
		return s.llamar(peticion{metodo: http.MethodPut, ruta: ruta, token: simulado.CredencialGestorDocumental, cuerpo: cuerpo, header: header})
	}
	permiso := func(codigo string, endpoints ...map[string]string) map[string]any {
		return map[string]any{"codigo": codigo, "descripcion": "Descripción de " + codigo, "endpoints": endpoints}
	}
	get := map[string]string{"metodo": "GET", "ruta": "/api/documentos"}

	r := registrar(map[string]any{"permisos": []any{
		permiso("documentos:leer", get), permiso("documentos:compartir", get), permiso("documentos:auditar", get),
	}}, nil).esperar(http.StatusOK).json()
	if strings.Join(aCadenas(r["agregados"]), ",") != "documentos:compartir" ||
		strings.Join(aCadenas(r["actualizados"]), ",") != "documentos:leer" ||
		strings.Join(aCadenas(r["retirados"]), ",") != "documentos:operar" ||
		strings.Join(aCadenas(r["reactivados"]), ",") != "documentos:auditar" ||
		len(r["permisos"].([]any)) != 4 {
		t.Fatalf("resultado inesperado: %v", r)
	}

	// Un código que ya registró otro servicio (E5)
	esperarMensaje(t, registrar(map[string]any{"permisos": []any{permiso("roles:administrar", get)}}, nil),
		http.StatusConflict, "usuarios-roles")
	registrar(map[string]any{"permisos": []any{permiso("documentos:leer", get), permiso("documentos:leer", get)}}, nil).
		esperar(http.StatusUnprocessableEntity)
	esperarMensaje(t, registrar(map[string]any{"permisos": []any{permiso("Documentos-Leer", get)}}, nil),
		http.StatusUnprocessableEntity, "recurso:accion")
	sinEndpoints := map[string]any{"codigo": "documentos:leer", "descripcion": "Leer", "endpoints": []any{}}
	registrar(map[string]any{"permisos": []any{sinEndpoints}}, nil).esperar(http.StatusUnprocessableEntity)

	// Idempotency-Key: misma clave y mismo catálogo, misma respuesta; con otro catálogo, 422
	clave := map[string]string{"Idempotency-Key": "ci-2026-12-17"}
	vacio := map[string]any{"permisos": []any{}}
	primera := registrar(vacio, clave).esperar(http.StatusOK).Body.String()
	if segunda := registrar(vacio, clave).esperar(http.StatusOK).Body.String(); segunda != primera {
		t.Fatalf("la misma clave debía devolver la misma respuesta:\n%s\n%s", primera, segunda)
	}
	registrar(map[string]any{"permisos": []any{permiso("documentos:leer", get)}}, clave).esperar(http.StatusUnprocessableEntity)
	registrar(vacio, map[string]string{"Idempotency-Key": "con espacios"}).esperar(http.StatusUnprocessableEntity)
}

func aCadenas(valor any) []string {
	resultado := []string{}
	for _, v := range valor.([]any) {
		resultado = append(resultado, v.(string))
	}
	return resultado
}

func TestCredencialDeServicioSoloRegistraSuCatalogo(t *testing.T) {
	s := nuevoServidorPrueba(t, opcionesServidor{registrarDev: true})
	const ruta = "/api/catalogos/gestor-documental"
	cuerpo := catalogoEjemplo

	// Sin credencial, con una inventada, con un JWT o con la cookie: 401
	esperarMensaje(t, s.llamar(peticion{metodo: http.MethodPut, ruta: ruta, cuerpo: cuerpo}),
		http.StatusUnauthorized, "credencial de servicio")
	esperarMensaje(t, s.llamar(peticion{metodo: http.MethodPut, ruta: ruta, cuerpo: cuerpo, token: prefijoCredencial + "inventada"}),
		http.StatusUnauthorized, "no es válida")
	token := s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/dev/tokens", cuerpo: map[string]any{"roles": []string{"administrador"}}}).
		esperar(http.StatusOK).json()["token"].(string)
	s.llamar(peticion{metodo: http.MethodPut, ruta: ruta, cuerpo: cuerpo, token: token}).esperar(http.StatusUnauthorized)
	s.llamar(peticion{metodo: http.MethodPut, ruta: ruta, cuerpo: cuerpo, cookie: s.comoAdmin()}).esperar(http.StatusUnauthorized)

	// La credencial de otro servicio, o de un servicio que no existe: 403
	esperarMensaje(t, s.llamar(peticion{metodo: http.MethodPut, ruta: "/api/catalogos/reservas", cuerpo: cuerpo, token: simulado.CredencialGestorDocumental}),
		http.StatusForbidden, "otro servicio")

	// La credencial no sirve como sesión de usuario
	s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/sesiones/actual", token: simulado.CredencialGestorDocumental}).
		esperar(http.StatusUnauthorized)
}

func TestConsultaDelCatalogo(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	llamar := func(ruta string) respuesta {
		return s.llamar(peticion{metodo: http.MethodGet, ruta: ruta, cookie: admin})
	}

	if todos := llamar("/api/catalogos").esperar(http.StatusOK).json(); len(todos["datos"].([]any)) != 2 {
		t.Fatalf("catálogos inesperados: %v", todos)
	}
	delProducto := llamar("/api/catalogos?producto=gestor_documental").esperar(http.StatusOK).json()
	datos := delProducto["datos"].([]any)
	if len(datos) != 1 || datos[0].(map[string]any)["servicio"].(map[string]any)["codigo"] != "gestor-documental" {
		t.Fatalf("catálogos del producto inesperados: %v", delProducto)
	}
	llamar("/api/catalogos?producto=no_existe").esperar(http.StatusNotFound)
	llamar("/api/catalogos?producto=Mal-Formado").esperar(http.StatusUnprocessableEntity)

	catalogo := llamar("/api/catalogos/gestor-documental").esperar(http.StatusOK).json()
	auditar := catalogo["permisos"].([]any)[0].(map[string]any)
	if auditar["codigo"] != "documentos:auditar" || auditar["estado"] != "retirado" || auditar["retirado_en"] == nil {
		t.Fatalf("el permiso retirado debe verse como tal: %v", auditar)
	}
	leer := catalogo["permisos"].([]any)[1].(map[string]any)
	if leer["estado"] != "activo" || len(leer["endpoints"].([]any)) != 2 {
		t.Fatalf("permiso inesperado: %v", leer)
	}
	llamar("/api/catalogos/no-existe").esperar(http.StatusNotFound)
}

func TestRolesPorProducto(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	llamar := func(metodo, ruta string, cuerpo any) respuesta {
		return s.llamar(peticion{metodo: metodo, ruta: ruta, cookie: admin, cuerpo: cuerpo})
	}
	rol := func(nombre string, permisos ...string) map[string]any {
		return map[string]any{"nombre": nombre, "permisos": permisos}
	}

	lista := llamar(http.MethodGet, rutaGestor+"/roles", nil).esperar(http.StatusOK).json()
	roles := lista["datos"].([]any)
	if len(roles) != 2 || roles[0].(map[string]any)["producto"] != "gestor_documental" {
		t.Fatalf("roles inesperados: %v", lista)
	}
	llamar(http.MethodGet, "/api/productos/no_existe/roles", nil).esperar(http.StatusNotFound)

	creado := llamar(http.MethodPost, rutaGestor+"/roles", rol("auditor", "documentos:leer")).esperar(http.StatusCreated).json()
	if creado["producto"] != "gestor_documental" {
		t.Fatalf("rol inesperado: %v", creado)
	}
	// E9: fuera de por_defecto, solo permisos activos de los servicios del producto
	esperarMensaje(t, llamar(http.MethodPost, rutaGestor+"/roles", rol("auditor", "informes:consultar")),
		http.StatusUnprocessableEntity, "no está en el catálogo")
	esperarMensaje(t, llamar(http.MethodPost, rutaGestor+"/roles", rol("auditor", "perfiles:operar")),
		http.StatusUnprocessableEntity, "que el producto no usa")
	esperarMensaje(t, llamar(http.MethodPost, rutaGestor+"/roles", rol("auditor", "documentos:auditar")),
		http.StatusUnprocessableEntity, "retirado")
	llamar(http.MethodPost, rutaGestor+"/roles", rol("lector", "documentos:leer")).esperar(http.StatusConflict)
	// En por_defecto se acepta texto libre, como en POST /api/roles
	llamar(http.MethodPost, "/api/productos/por_defecto/roles", rol("auditor", "informes:consultar")).esperar(http.StatusCreated)
	llamar(http.MethodPost, "/api/productos/no_existe/roles", rol("auditor")).esperar(http.StatusNotFound)

	llamar(http.MethodGet, rutaRolGestor, nil).esperar(http.StatusOK)
	// El rol administrador es de por_defecto: en otro producto no existe
	llamar(http.MethodGet, rutaGestor+"/roles/"+ejemploIDRol, nil).esperar(http.StatusNotFound)

	editado := llamar(http.MethodPatch, rutaRolGestor, map[string]any{"descripcion": "Lee", "permisos": []string{"documentos:leer", "documentos:operar"}}).
		esperar(http.StatusOK).json()
	if editado["descripcion"] != "Lee" || len(editado["permisos"].([]any)) != 2 {
		t.Fatalf("rol inesperado: %v", editado)
	}
	llamar(http.MethodPatch, rutaRolGestor, map[string]any{"permisos": []string{"documentos:auditar"}}).
		esperar(http.StatusUnprocessableEntity)
	llamar(http.MethodPatch, "/api/productos/por_defecto/roles/"+ejemploIDRol, map[string]string{"descripcion": "x"}).
		esperar(http.StatusConflict)
	llamar(http.MethodPatch, rutaGestor+"/roles/"+ejemploIDRol, map[string]string{"descripcion": "x"}).esperar(http.StatusNotFound)

	llamar(http.MethodDelete, rutaRolGestor, nil).esperar(http.StatusConflict)
	llamar(http.MethodDelete, "/api/productos/por_defecto/roles/"+ejemploIDRol, nil).esperar(http.StatusConflict)
	llamar(http.MethodDelete, "/api/productos/por_defecto/roles/"+idRolOperadorSeed, nil).esperar(http.StatusConflict)
	llamar(http.MethodDelete, rutaGestor+"/roles/"+ejemploIDRol, nil).esperar(http.StatusNotFound)
}

// idRolOperadorSeed es el rol operador del seed
const idRolOperadorSeed = "22222222-2222-4222-8222-222222222222"

func TestAsignacionPorProducto(t *testing.T) {
	s := nuevoServidorPrueba(t)
	admin := s.comoAdmin()
	llamar := func(metodo, ruta string, cuerpo any) respuesta {
		return s.llamar(peticion{metodo: metodo, ruta: ruta, cookie: admin, cuerpo: cuerpo})
	}
	rutaLector := rutaGestor + "/usuarios/" + idLectorDocumentos + "/roles"

	roles := llamar(http.MethodGet, rutaLector, nil).esperar(http.StatusOK).json()
	if r := roles["roles"].([]any); len(r) != 1 || r[0].(map[string]any)["nombre"] != "lector" {
		t.Fatalf("roles inesperados: %v", roles)
	}
	vacios := llamar(http.MethodGet, rutaGestor+"/usuarios/"+ejemploIDUsuario+"/roles", nil).esperar(http.StatusOK).json()
	if len(vacios["roles"].([]any)) != 0 {
		t.Fatalf("el admin no tiene roles en el gestor: %v", vacios)
	}
	llamar(http.MethodGet, rutaGestor+"/usuarios/"+idRolOperadorSeed+"/roles", nil).esperar(http.StatusNotFound)
	llamar(http.MethodGet, "/api/productos/no_existe/usuarios/"+idLectorDocumentos+"/roles", nil).esperar(http.StatusNotFound)

	asignar := func(ruta string, roles ...string) respuesta {
		return llamar(http.MethodPut, ruta, map[string]any{"roles": roles})
	}
	asignar(rutaLector, simulado.IDRolEditorGestor.String(), simulado.IDRolLectorGestor.String()).esperar(http.StatusOK)
	esperarMensaje(t, asignar(rutaLector, ejemploIDRol), http.StatusUnprocessableEntity, "no es del producto")
	asignar("/api/productos/por_defecto/usuarios/"+ejemploIDUsuario+"/roles", idRolOperadorSeed).esperar(http.StatusConflict)
	asignar(rutaGestor + "/usuarios/" + idRolOperadorSeed + "/roles").esperar(http.StatusNotFound)
	asignar("/api/productos/no_existe/usuarios/" + idLectorDocumentos + "/roles").esperar(http.StatusNotFound)
}

func TestLoginYTokenDePruebaConProducto(t *testing.T) {
	s := nuevoServidorPrueba(t, opcionesServidor{registrarDev: true})
	login := func(producto string) respuesta {
		return s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/sesiones", cuerpo: map[string]string{
			"correo": "admin@dev.local", "contrasena": "admin-dev-local", "producto": producto,
		}})
	}

	// Hasta M4 el producto solo se valida: la sesión sigue siendo de por_defecto
	for _, producto := range []string{"por_defecto", "gestor_documental"} {
		if u := login(producto).esperar(http.StatusOK).json(); u["producto"] != "por_defecto" {
			t.Fatalf("%s: producto inesperado: %v", producto, u)
		}
	}
	esperarMensaje(t, login("no_existe"), http.StatusUnprocessableEntity, "El producto no_existe no existe")
	esperarMensaje(t, login("gestor-documental"), http.StatusUnprocessableEntity, "guion bajo")
	actual := s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/sesiones/actual", cookie: s.comoAdmin()}).
		esperar(http.StatusOK).json()
	if actual["producto"] != "por_defecto" {
		t.Fatalf("sesión inesperada: %v", actual)
	}

	token := func(producto string) respuesta {
		return s.llamar(peticion{metodo: http.MethodPost, ruta: "/api/dev/tokens", cuerpo: map[string]any{
			"roles": []string{"operador"}, "producto": producto,
		}})
	}
	claims := token("gestor_documental").esperar(http.StatusOK).json()["claims"].(map[string]any)
	if claims["producto"] != "por_defecto" {
		t.Fatalf("claims inesperados: %v", claims)
	}
	token("no_existe").esperar(http.StatusUnprocessableEntity)

	roles := s.llamar(peticion{metodo: http.MethodGet, ruta: "/api/roles", cookie: s.comoAdmin()}).esperar(http.StatusOK).json()
	if roles["datos"].([]any)[0].(map[string]any)["producto"] != "por_defecto" {
		t.Fatalf("GET /api/roles es de por_defecto: %v", roles)
	}
}
