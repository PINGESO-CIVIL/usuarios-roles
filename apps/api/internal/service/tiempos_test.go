package service_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service/tokens"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// El login con un correo que no existe tarda lo mismo que con un correo que existe y una
// contraseña incorrecta: en los dos casos se compara contra un hash bcrypt del mismo costo
// Si el correo inexistente respondiera mucho más rápido, se podría saber qué correos están
// registrados midiendo el tiempo
func TestLoginTardaLoMismoExistaONoElCorreo(t *testing.T) {
	if testing.Short() {
		t.Skip("mide tiempos con bcrypt de costo real")
	}
	const costo = 10 // con el costo mínimo las comparaciones duran tan poco que el ruido domina
	m := memoria.Nueva()
	if err := memoria.CargarSeed(context.Background(), m, costo); err != nil {
		t.Fatal(err)
	}
	emisor := tokens.NuevoEmisor(llave, "pingeso-identidad", "pingeso", 15*time.Minute)
	s, err := service.NuevoSesiones(m, m, emisor, costo, relojFijo)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	medir := func(correo string) time.Duration {
		inicio := time.Now()
		_, err := s.Iniciar(ctx, correo, "no-es-la-clave")
		esperar(t, err, service.ErrCredenciales)
		return time.Since(inicio)
	}

	// Se alternan los dos casos para que una pausa del sistema afecte a ambos por igual
	// Cada correo existente recibe solo 2 fallos, lejos del bloqueo por fuerza bruta
	var existe, noExiste []time.Duration
	for i, correo := range []string{"admin@dev.local", "operador@dev.local", "admin@dev.local", "operador@dev.local", "usuario@dev.local"} {
		existe = append(existe, medir(correo))
		noExiste = append(noExiste, medir(fmt.Sprintf("nadie%d@ejemplo.cl", i)))
	}
	mediana := func(d []time.Duration) time.Duration {
		slices.Sort(d)
		return d[len(d)/2]
	}
	a, b := mediana(existe), mediana(noExiste)
	if b < a/2 || b > a*2 {
		t.Fatalf("los tiempos no se parecen: correo existente %v, inexistente %v", a, b)
	}
	t.Logf("mediana con correo existente %v, inexistente %v", a, b)
}
