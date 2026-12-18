package api

import (
	"net/http"
	"net/url"
	"slices"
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
// cookie de sesión. Se aceptan si el Origin es el mismo origen que atiende la petición o uno
// de los permitidos (FRONTEND_URL y ORIGENES_PERMITIDOS), si no, se responde 403
// Sin Origin, se rechaza solo si el navegador avisa con Sec-Fetch-Site que viene de otro sitio
// SameSite=Lax ya impide que otro sitio mande la cookie en un POST, esto es una segunda barrera
// Las llamadas entre servicios usan Authorization: Bearer y no llevan cookie, así que no se tocan
// Sin orígenes permitidos configurados no revisa nada
func middlewareOrigen(api huma.API, permitidos []string) func(huma.Context, func(huma.Context)) {
	lista := make([]string, 0, len(permitidos))
	for _, p := range permitidos {
		if o := origenDe(p); o != "" {
			lista = append(lista, o)
		}
	}
	return func(ctx huma.Context, next func(huma.Context)) {
		if len(lista) == 0 || !cambiaDatos(ctx.Method()) {
			next(ctx)
			return
		}
		if _, err := huma.ReadCookie(ctx, nombreCookie); err != nil {
			next(ctx)
			return
		}
		origen := ctx.Header("Origin")
		ajeno := false
		if origen != "" {
			o := origenDe(origen)
			ajeno = o == "" || (o != mismoOrigen(ctx) && !slices.Contains(lista, o))
		} else if ctx.Header("Sec-Fetch-Site") == "cross-site" {
			ajeno = true
		}
		if ajeno {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "La petición viene de un origen no permitido")
			return
		}
		next(ctx)
	}
}

// mismoOrigen es el origen que ve el navegador para esta petición: el esquema sale de
// X-Forwarded-Proto (lo pone el spa-server) o de la conexión, y el host de la cabecera Host
// (el spa-server y el proxy de Vite la conservan). Un sitio ajeno no puede cambiar Host ni
// agregar X-Forwarded-Proto sin un preflight de CORS, que la API no acepta
func mismoOrigen(ctx huma.Context) string {
	host := ctx.Host()
	if host == "" {
		return ""
	}
	esquema := "http"
	if ctx.TLS() != nil {
		esquema = "https"
	}
	if reenviado, _, _ := strings.Cut(ctx.Header("X-Forwarded-Proto"), ","); reenviado != "" {
		switch r := strings.ToLower(strings.TrimSpace(reenviado)); r {
		case "http", "https":
			esquema = r
		}
	}
	return strings.ToLower(esquema + "://" + host)
}

func cambiaDatos(metodo string) bool {
	switch metodo {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}
