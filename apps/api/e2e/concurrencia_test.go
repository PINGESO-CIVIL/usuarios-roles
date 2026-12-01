package e2e

import (
	"net/http"
	"slices"
	"sync"
	"testing"
)

// altasSimultaneas es cuántas altas con el mismo correo se envían a la vez
const altasSimultaneas = 20

// Escenario de dificultad alta (DAS §9): altas simultáneas con el mismo correo y, con la
// cuenta que queda, operaciones encadenadas hasta desactivarla
// Protege MF-22: el índice único sobre lower(correo) deja pasar exactamente una de las altas
func TestAltasSimultaneasYCicloDeVida(t *testing.T) {
	rep := nuevoReporte("concurrencia",
		"Escenario: altas simultáneas con el mismo correo y ciclo de vida de la cuenta",
		"Protege MF-22 (correo único sin distinguir mayúsculas) y MF-40 (una cuenta no activa no inicia sesión).")
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	rep.seccion("1. Altas simultáneas")
	const contrasena = "clave-de-carrera-1"
	estados := make([]int, altasSimultaneas)
	cuerpos := make([]respuesta, altasSimultaneas)
	errores := make([]error, altasSimultaneas)
	var listos, todos sync.WaitGroup
	listos.Add(altasSimultaneas)
	salida := make(chan struct{})
	for i := range altasSimultaneas {
		todos.Add(1)
		go func() {
			defer todos.Done()
			// La mitad usa mayúsculas: el correo es único sin distinguirlas
			correo := "carrera@ejemplo.cl"
			if i%2 == 1 {
				correo = "Carrera@Ejemplo.CL"
			}
			c := admin.copia()
			listos.Done()
			<-salida // todas salen a la vez
			cuerpos[i], errores[i] = c.hacer(http.MethodPost, "/api/usuarios", map[string]any{"correo": correo, "contrasena": contrasena})
			estados[i] = cuerpos[i].estado
		}()
	}
	listos.Wait()
	close(salida)
	todos.Wait()
	for _, err := range errores {
		if err != nil {
			t.Fatal(err)
		}
	}
	rep.conteo("20 altas a la vez con carrera@ejemplo.cl, en minúsculas y mayúsculas", estados)
	if obtenido := contarEstados(estados); obtenido != "1 × 201, 19 × 409" {
		t.Errorf("se esperaba exactamente 1 × 201 y 19 × 409, llegó %s", obtenido)
	}
	for _, r := range cuerpos {
		if r.estado == http.StatusConflict {
			esperar(t, r, http.StatusConflict) // el 409 también viene en RFC 9457
		}
	}
	creadas := slices.IndexFunc(cuerpos, func(r respuesta) bool { return r.estado == http.StatusCreated })
	if creadas < 0 {
		t.Fatal("ninguna alta respondió 201")
	}
	nuevo := leer[usuario](t, cuerpos[creadas])
	rep.dato("correo guardado", nuevo.Correo)
	rep.dato("estado inicial", nuevo.Estado)
	todosLosCarrera := leer[listaUsuarios](t, admin.llamar(t, http.MethodGet, "/api/usuarios?correo=carrera", nil))
	rep.dato("cuentas con ese correo en la base", todosLosCarrera.Paginacion.Total)

	rep.seccion("2. La cuenta nueva inicia sesión")
	cuenta := nuevoCliente()
	rep.paso("login con la contraseña correcta", cuenta.iniciarSesion(t, "CARRERA@ejemplo.cl", contrasena))
	actual := leer[usuarioActual](t, cuenta.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	rep.dato("roles", nombresDeRoles(actual.Roles))
	rep.dato("permisos", lista(actual.Permisos))

	rep.seccion("3. Se le asigna un rol")
	creado := admin.llamar(t, http.MethodPost, "/api/roles", map[string]any{
		"nombre": "recepcion_carrera", "descripcion": "Rol del escenario de concurrencia",
		"permisos": []string{"reservas:operar", "reservas:consultar"},
	})
	rep.paso("crear el rol recepcion_carrera", creado)
	r := leer[rol](t, creado)
	asignado := admin.llamar(t, http.MethodPut, "/api/usuarios/"+nuevo.ID+"/roles", map[string]any{"roles": []string{r.ID}})
	rep.paso("asignar el rol a la cuenta", asignado)
	rep.paso("login otra vez, para que el token traiga el rol", cuenta.iniciarSesion(t, "carrera@ejemplo.cl", contrasena))
	actual = leer[usuarioActual](t, cuenta.llamar(t, http.MethodGet, "/api/sesiones/actual", nil))
	rep.dato("roles", nombresDeRoles(actual.Roles))
	rep.dato("permisos", lista(actual.Permisos))
	if !slices.Contains(actual.Permisos, "reservas:operar") {
		t.Errorf("la sesión debía traer el permiso del rol asignado: %v", actual.Permisos)
	}

	rep.seccion("4. Bloqueo")
	rep.paso("bloquear la cuenta", admin.llamar(t, http.MethodPatch, "/api/usuarios/"+nuevo.ID, map[string]any{"estado": "bloqueado"}))
	bloqueada := nuevoCliente()
	rep.paso("login con la contraseña correcta", bloqueada.iniciarSesion(t, "carrera@ejemplo.cl", contrasena))
	rep.paso("login con una contraseña incorrecta", bloqueada.iniciarSesion(t, "carrera@ejemplo.cl", "no-es-la-clave"))

	rep.seccion("5. Desactivación")
	rep.paso("desactivar la cuenta", admin.llamar(t, http.MethodDelete, "/api/usuarios/"+nuevo.ID, nil))
	final := leer[usuario](t, admin.llamar(t, http.MethodGet, "/api/usuarios/"+nuevo.ID, nil))
	rep.dato("estado final", final.Estado)
	rep.paso("login con la contraseña correcta", bloqueada.iniciarSesion(t, "carrera@ejemplo.cl", contrasena))
	rep.paso("el rol asignado no se puede eliminar", admin.llamar(t, http.MethodDelete, "/api/roles/"+r.ID, nil))

	rep.comparar(t)
}
