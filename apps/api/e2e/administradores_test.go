package e2e

import (
	"net/http"
	"sync"
	"testing"
)

// Escenario 2 (MF-24): con dos administradores activos, dos bajas simultáneas no pueden
// dejar al sistema sin administradores; exactamente una debe pasar y la otra recibir 409
//
// Hoy la revisión y el guardado no están en una misma transacción y las dos bajas pasan
// (auditoría del 1/12: 100 de 100 intentos). Se activa cuando el arreglo de MF-24 esté en main
func TestBajasSimultaneasDeLosDosUltimosAdministradores(t *testing.T) {
	t.Skip("pendiente del arreglo de MF-24 (último administrador en una transacción)")

	rep := nuevoReporte("administradores",
		"Escenario: bajas simultáneas de los dos últimos administradores",
		"Protege MF-24: siempre queda al menos un administrador activo.")
	admin := sesionDe(t, correoAdmin, contrasenaAdmin)

	rep.seccion("Preparación")
	r := admin.llamar(t, http.MethodPost, "/api/usuarios", map[string]any{
		"correo": "segundo.admin@ejemplo.cl", "contrasena": "clave-segundo-admin", "roles": []string{idRolAdministrador},
	})
	rep.paso("crear un segundo administrador", r)
	segundo := leer[usuario](t, r)

	rep.seccion("Bajas simultáneas")
	ids := []string{idAdminSeed, segundo.ID}
	estados := make([]int, len(ids))
	errores := make([]error, len(ids))
	var todos sync.WaitGroup
	salida := make(chan struct{})
	for i, id := range ids {
		todos.Add(1)
		go func() {
			defer todos.Done()
			c := admin.copia()
			<-salida
			var resp respuesta
			resp, errores[i] = c.hacer(http.MethodDelete, "/api/usuarios/"+id, nil)
			estados[i] = resp.estado
		}()
	}
	close(salida)
	todos.Wait()
	for _, err := range errores {
		if err != nil {
			t.Fatal(err)
		}
	}
	rep.conteo("desactivar a los dos a la vez", estados)
	if obtenido := contarEstados(estados); obtenido != "1 × 204, 1 × 409" {
		t.Errorf("se esperaba 1 × 204 y 1 × 409, llegó %s", obtenido)
	}
	activos := leer[listaUsuarios](t, admin.llamar(t, http.MethodGet, "/api/usuarios?estado=activo&limite=100", nil))
	n := 0
	for _, u := range activos.Datos {
		for _, x := range u.Roles {
			if x.ID == idRolAdministrador {
				n++
			}
		}
	}
	rep.dato("administradores activos al final", n)

	// Deja la base como estaba para las demás pruebas: el del seed activo y el segundo, no
	// El token del administrador sigue valiendo aunque su cuenta quede inactiva (MF-27)
	rep.seccion("Restauración")
	rep.paso("reactivar al administrador del seed", admin.llamar(t, http.MethodPatch, "/api/usuarios/"+idAdminSeed, map[string]any{"estado": "activo"}))
	rep.paso("desactivar al segundo administrador", admin.llamar(t, http.MethodDelete, "/api/usuarios/"+segundo.ID, nil))

	rep.comparar(t)
}
