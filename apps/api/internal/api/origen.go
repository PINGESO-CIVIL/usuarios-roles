package api

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// origenDe deja solo el esquema y el host de una URL, como viene en la cabecera Origin
func origenDe(u string) string {
	p, err := url.Parse(strings.TrimSpace(u))
	if err != nil || p.Scheme == "" || p.Host == "" {
		return ""
	}
	return strings.ToLower(p.Scheme + "://" + p.Host)
}

// middlewareOrigen protege contra CSRF las operaciones que cambian datos y llegan con la
// cookie de sesión: si el navegador dice que la petición viene de otro sitio, se rechaza con 403
// SameSite=Lax ya impide que otro sitio mande la cookie en un POST, esto es una segunda barrera
// Las llamadas entre servicios usan Authorization: Bearer y no llevan cookie, así que no se tocan
// Sin origen permitido configurado no revisa nada
func middlewareOrigen(api huma.API, permitido string) func(huma.Context, func(huma.Context)) {
	permitido = origenDe(permitido)
	return func(ctx huma.Context, next func(huma.Context)) {
		if permitido == "" || !cambiaDatos(ctx.Method()) {
			next(ctx)
			return
		}
		if _, err := huma.ReadCookie(ctx, nombreCookie); err != nil {
			next(ctx)
			return
		}
		origen := ctx.Header("Origin")
		ajeno := origen != "" && origenDe(origen) != permitido
		// Sin Origin, el navegador igual avisa con Sec-Fetch-Site si la petición viene de otro sitio
		if origen == "" && ctx.Header("Sec-Fetch-Site") == "cross-site" {
			ajeno = true
		}
		if ajeno {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "La petición viene de un origen no permitido")
			return
		}
		next(ctx)
	}
}

func cambiaDatos(metodo string) bool {
	switch metodo {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}
