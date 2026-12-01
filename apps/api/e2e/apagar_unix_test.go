//go:build !windows

package e2e

import (
	"os"
	"syscall"
)

// coberturaSoportada: con SIGTERM la API cierra en orden y escribe su cobertura
const coberturaSoportada = true

func detener(p *os.Process) error {
	return p.Signal(syscall.SIGTERM)
}
