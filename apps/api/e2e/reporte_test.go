package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// reporte arma un resumen determinista de un escenario: solo pasos, códigos de estado y
// datos estables (nombres, correos, permisos), nunca ids, tokens, fechas ni tiempos
// Al terminar se compara con testdata/<archivo>.golden.md; con -update se regenera
type reporte struct {
	archivo string
	lineas  []string
}

func nuevoReporte(archivo, titulo, descripcion string) *reporte {
	return &reporte{archivo: archivo, lineas: []string{"# " + titulo, "", descripcion}}
}

// seccion abre un apartado del escenario
func (r *reporte) seccion(titulo string) {
	r.lineas = append(r.lineas, "", "## "+titulo, "")
}

// paso anota una llamada y el estado con que respondió
func (r *reporte) paso(descripcion string, resp respuesta) {
	r.lineas = append(r.lineas, fmt.Sprintf("- %s: %d", descripcion, resp.estado))
}

// dato anota un valor estable que el escenario verificó
func (r *reporte) dato(descripcion string, valor any) {
	r.lineas = append(r.lineas, fmt.Sprintf("- %s: %v", descripcion, valor))
}

// conteo anota cuántas respuestas hubo de cada estado, ordenadas por código
func (r *reporte) conteo(descripcion string, estados []int) {
	r.lineas = append(r.lineas, fmt.Sprintf("- %s: %s", descripcion, contarEstados(estados)))
}

// contarEstados resume una lista de estados como "1 × 201, 19 × 409"
func contarEstados(estados []int) string {
	cuenta := map[int]int{}
	for _, e := range estados {
		cuenta[e]++
	}
	codigos := make([]int, 0, len(cuenta))
	for c := range cuenta {
		codigos = append(codigos, c)
	}
	slices.Sort(codigos)
	partes := make([]string, 0, len(codigos))
	for _, c := range codigos {
		partes = append(partes, fmt.Sprintf("%d × %d", cuenta[c], c))
	}
	return strings.Join(partes, ", ")
}

// comparar revisa el reporte contra su golden, o lo reescribe con -update
func (r *reporte) comparar(t *testing.T) {
	t.Helper()
	obtenido := strings.Join(r.lineas, "\n") + "\n"
	ruta := filepath.Join("testdata", r.archivo+".golden.md")
	if *actualizar {
		if err := os.WriteFile(ruta, []byte(obtenido), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	esperado, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer %s (se genera con -update): %v", ruta, err)
	}
	if limpio := strings.ReplaceAll(string(esperado), "\r\n", "\n"); limpio != obtenido {
		t.Fatalf("el reporte no coincide con %s\n--- esperado\n%s\n--- obtenido\n%s", ruta, limpio, obtenido)
	}
}
