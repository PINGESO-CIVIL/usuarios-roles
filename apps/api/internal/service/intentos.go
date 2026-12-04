package service

import (
	"sync"
	"time"
)

// Límite de intentos fallidos de login por correo, contra ataques de fuerza bruta
const (
	maxIntentosFallidos = 5
	ventanaIntentos     = 15 * time.Minute
	duracionBloqueo     = 15 * time.Minute
	// Desde cuántos correos guardados se limpian los que ya no importan
	limpiarDesde = 1000
)

// intentosLogin cuenta los fallos por correo, exista o no el correo, para no revelar cuáles
// están registrados
// Vive en memoria de cada instancia de la API: si se reinicia, los contadores vuelven a cero
type intentosLogin struct {
	mu     sync.Mutex
	correo map[string]*registroIntentos
}

type registroIntentos struct {
	fallos         int
	primerFallo    time.Time
	bloqueadoHasta time.Time
}

func nuevosIntentosLogin() *intentosLogin {
	return &intentosLogin{correo: map[string]*registroIntentos{}}
}

// bloqueado dice si el correo está bloqueado en este momento
func (i *intentosLogin) bloqueado(correo string, ahora time.Time) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, ok := i.correo[correo]
	return ok && ahora.Before(r.bloqueadoHasta)
}

// fallo anota un intento fallido y bloquea el correo al llegar al máximo dentro de la ventana
func (i *intentosLogin) fallo(correo string, ahora time.Time) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(i.correo) >= limpiarDesde {
		i.limpiar(ahora)
	}
	r, ok := i.correo[correo]
	if !ok || ahora.Sub(r.primerFallo) > ventanaIntentos {
		r = &registroIntentos{primerFallo: ahora}
		i.correo[correo] = r
	}
	r.fallos++
	if r.fallos >= maxIntentosFallidos {
		r.bloqueadoHasta = ahora.Add(duracionBloqueo)
		r.fallos = 0
		r.primerFallo = ahora
	}
}

// exito borra los fallos del correo
func (i *intentosLogin) exito(correo string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.correo, correo)
}

// limpiar quita los correos sin bloqueo vigente y con la ventana vencida
// Se llama con el candado tomado
func (i *intentosLogin) limpiar(ahora time.Time) {
	for c, r := range i.correo {
		if !ahora.Before(r.bloqueadoHasta) && ahora.Sub(r.primerFallo) > ventanaIntentos {
			delete(i.correo, c)
		}
	}
}
