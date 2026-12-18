// Paquete config carga y valida la configuración del servicio desde variables de entorno
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

// Límites aceptados para JWT_TTL
const (
	ttlMinimo = time.Minute
	ttlMaximo = 24 * time.Hour
)

// Configuracion reúne todas las variables de entorno que necesita el servicio
type Configuracion struct {
	Puerto      string // API_PORT: puerto interno, siempre 8080
	Ambiente    string // API_ENV: dev, test o prod
	DatabaseURL string // DATABASE_URL: conexión a la base propia
	FrontendURL string // FRONTEND_URL: origen permitido y base de enlaces
	// OrigenesPermitidos son los orígenes (esquema://host[:puerto]) desde los que se aceptan
	// cambios con la cookie de sesión, además del mismo origen de la petición. Junta el origen
	// de FRONTEND_URL con ORIGENES_PERMITIDOS, y en dev, si esa variable falta, los del front local
	OrigenesPermitidos []string
	ZonaHoraria        string // TZ: America/Santiago

	JWTEmisor    string        // JWT_EMISOR: valor del claim iss
	JWTAudiencia string        // JWT_AUDIENCIA: valor del claim aud
	JWTTTL       time.Duration // JWT_TTL: duración de cada token, por ejemplo 15m
	// JWTLlavePrivadaArchivo es la ruta al PEM con la llave RSA de firma
	// (JWT_LLAVE_PRIVADA_ARCHIVO). Es obligatoria salvo en dev
	JWTLlavePrivadaArchivo string
}

// ambientesValidos son los únicos valores aceptados para API_ENV
var ambientesValidos = []string{"dev", "test", "prod"}

// Cargar lee las variables de entorno y devuelve un error si falta alguna obligatoria
// o si tiene un valor inválido, el proceso debe terminar si Cargar falla
func Cargar() (Configuracion, error) {
	cfg := Configuracion{
		Puerto:                 os.Getenv("API_PORT"),
		Ambiente:               os.Getenv("API_ENV"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		FrontendURL:            os.Getenv("FRONTEND_URL"),
		ZonaHoraria:            os.Getenv("TZ"),
		JWTEmisor:              os.Getenv("JWT_EMISOR"),
		JWTAudiencia:           os.Getenv("JWT_AUDIENCIA"),
		JWTLlavePrivadaArchivo: os.Getenv("JWT_LLAVE_PRIVADA_ARCHIVO"),
	}
	ttl := os.Getenv("JWT_TTL")

	obligatorias := []struct{ nombre, valor string }{
		{"API_PORT", cfg.Puerto},
		{"API_ENV", cfg.Ambiente},
		{"DATABASE_URL", cfg.DatabaseURL},
		{"FRONTEND_URL", cfg.FrontendURL},
		{"TZ", cfg.ZonaHoraria},
		{"JWT_EMISOR", cfg.JWTEmisor},
		{"JWT_AUDIENCIA", cfg.JWTAudiencia},
		{"JWT_TTL", ttl},
	}
	var faltantes []string
	for _, v := range obligatorias {
		if v.valor == "" {
			faltantes = append(faltantes, v.nombre)
		}
	}
	// Solo en dev se permite arrancar sin llave, se genera una en memoria
	if cfg.Ambiente != "dev" && cfg.JWTLlavePrivadaArchivo == "" {
		faltantes = append(faltantes, "JWT_LLAVE_PRIVADA_ARCHIVO")
	}
	if len(faltantes) > 0 {
		return Configuracion{}, fmt.Errorf("faltan variables de entorno obligatorias: %s", strings.Join(faltantes, ", "))
	}

	if !slices.Contains(ambientesValidos, cfg.Ambiente) {
		return Configuracion{}, errors.New("API_ENV debe ser dev, test o prod")
	}

	duracion, err := time.ParseDuration(ttl)
	if err != nil {
		return Configuracion{}, errors.New("JWT_TTL debe ser una duración, por ejemplo 15m")
	}
	if duracion < ttlMinimo || duracion > ttlMaximo {
		return Configuracion{}, fmt.Errorf("JWT_TTL debe estar entre %s y %s", ttlMinimo, ttlMaximo)
	}
	cfg.JWTTTL = duracion

	origenes, err := armarOrigenesPermitidos(cfg.Ambiente, cfg.FrontendURL, os.Getenv("ORIGENES_PERMITIDOS"))
	if err != nil {
		return Configuracion{}, err
	}
	cfg.OrigenesPermitidos = origenes
	return cfg, nil
}

// origenesDesarrollo son los orígenes del front local que se aceptan en dev si
// ORIGENES_PERMITIDOS no está definida: el navegador trata localhost y 127.0.0.1 como distintos
var origenesDesarrollo = []string{"http://localhost:5160", "http://127.0.0.1:5160"}

// armarOrigenesPermitidos junta el origen de FRONTEND_URL con la lista de ORIGENES_PERMITIDOS
// Cada valor de la lista debe ser esquema://host[:puerto], con esquema http o https, sin ruta,
// query, fragmento, usuario ni comodines. En test y prod no se agrega nada por defecto
func armarOrigenesPermitidos(ambiente, frontendURL, lista string) ([]string, error) {
	var origenes []string
	agregar := func(o string) {
		if o != "" && !slices.Contains(origenes, o) {
			origenes = append(origenes, o)
		}
	}
	// FRONTEND_URL puede traer una ruta (es también la base de los enlaces), de ella solo se
	// toma el origen. Se mantiene como antes: si no tiene un origen reconocible no se agrega
	if u, err := url.Parse(strings.TrimSpace(frontendURL)); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		agregar(strings.ToLower(u.Scheme + "://" + u.Host))
	}

	valores := strings.Split(lista, ",")
	if strings.TrimSpace(lista) == "" {
		valores = nil
		if ambiente == "dev" {
			valores = origenesDesarrollo
		}
	}
	for _, v := range valores {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		o, err := validarOrigen(v)
		if err != nil {
			return nil, fmt.Errorf("ORIGENES_PERMITIDOS tiene un valor inválido %q: %w", v, err)
		}
		agregar(o)
	}
	return origenes, nil
}

// validarOrigen revisa que el valor sea un origen exacto y lo devuelve en minúsculas
func validarOrigen(v string) (string, error) {
	if strings.Contains(v, "*") {
		return "", errors.New("no se aceptan comodines")
	}
	u, err := url.Parse(v)
	if err != nil {
		return "", errors.New("no es una URL")
	}
	switch {
	case u.Scheme != "http" && u.Scheme != "https":
		return "", errors.New("debe empezar con http:// o https://")
	case u.Host == "" || u.Hostname() == "":
		return "", errors.New("falta el host")
	case u.User != nil:
		return "", errors.New("no puede llevar usuario")
	case u.Path != "" || u.RawPath != "":
		return "", errors.New("no puede llevar ruta, ni siquiera una / al final")
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(v, "#"):
		return "", errors.New("no puede llevar query ni fragmento")
	}
	return strings.ToLower(u.Scheme + "://" + u.Host), nil
}

// EsProduccion indica si el servicio corre en producción, donde no se publica la documentación
func (c Configuracion) EsProduccion() bool {
	return c.Ambiente == "prod"
}

// EsDesarrollo indica si el servicio corre en desarrollo local, solo ahí existe
// POST /api/dev/tokens y se permite generar la llave de firma en memoria
func (c Configuracion) EsDesarrollo() bool {
	return c.Ambiente == "dev"
}
