//go:build windows

package e2e

import "os"

// coberturaSoportada: Windows no puede enviar SIGTERM a otro proceso; la API se termina a la
// fuerza y no escribe cobertura, así que en Windows el e2e corre sin ella
const coberturaSoportada = false

func detener(p *os.Process) error {
	return p.Kill()
}
