package api

import (
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// Valores de x-permiso que no son un permiso <recurso>:<accion>
const (
	permisoPublico     = "publico"
	permisoAutenticado = "autenticado"
	// permisoServicio exige una credencial de servicio del mismo {servicio} de la ruta, no un JWT
	permisoServicio = "servicio"
)

// prefijoCredencial distingue una credencial de servicio de un JWT en Authorization: Bearer
const prefijoCredencial = "srv_"

// Claves de Operation.Metadata que lee el middleware
const (
	metaPermiso       = "permiso"
	metaPermitePropio = "permitePropioUsuario"
)

// nombreCookie es la cookie que lleva el JWT en el navegador
const nombreCookie = "sesion"

// publica marca una operación sin autenticación
func publica(op huma.Operation) huma.Operation {
	return conPermiso(op, permisoPublico, false)
}

// autenticada exige un token válido, sin permiso específico
func autenticada(op huma.Operation) huma.Operation {
	return conPermiso(op, permisoAutenticado, false)
}

// requiere exige un token válido con el permiso indicado
func requiere(op huma.Operation, permiso string) huma.Operation {
	return conPermiso(op, permiso, false)
}

// requiereOPropio exige el permiso, salvo que el usuario actúe sobre sí mismo
// El middleware solo exige el token; el service decide si es el propio usuario
func requiereOPropio(op huma.Operation, permiso string) huma.Operation {
	return conPermiso(op, permiso, true)
}

// deServicio exige una credencial de servicio cuyo servicio sea el {servicio} de la ruta
func deServicio(op huma.Operation) huma.Operation {
	op.Metadata = map[string]any{metaPermiso: permisoServicio, metaPermitePropio: false}
	op.Extensions = map[string]any{"x-permiso": permisoServicio}
	op.Security = []map[string][]string{{esquemaServicio: {}}}
	op.Errors = append(op.Errors, http.StatusUnauthorized, http.StatusForbidden)
	return op
}

// conPermiso deja el permiso visible en el contrato (security y x-permiso) y en
// Metadata, donde lo lee el middleware
func conPermiso(op huma.Operation, permiso string, propio bool) huma.Operation {
	op.Metadata = map[string]any{metaPermiso: permiso, metaPermitePropio: propio}
	op.Extensions = map[string]any{"x-permiso": permiso}
	if propio {
		op.Extensions["x-permite-propio-usuario"] = true
	}
	if permiso == permisoPublico {
		return op
	}
	op.Security = []map[string][]string{{esquemaCookie: {}}, {esquemaBearer: {}}}
	op.Errors = append(op.Errors, http.StatusUnauthorized)
	if permiso != permisoAutenticado || propio {
		op.Errors = append(op.Errors, http.StatusForbidden)
	}
	return op
}

// middlewareAutenticacion lee el token del header Authorization (Bearer) o de la cookie,
// lo valida, deja la sesión en el contexto y aplica el permiso de la operación
// Una operación sin permiso declarado se trata como "autenticado", falla cerrado
// Las operaciones con x-permiso servicio solo aceptan una credencial de servicio, y las demás
// solo un JWT: una credencial srv_ nunca pasa como sesión de usuario
func middlewareAutenticacion(api huma.API, sesiones ServicioSesiones, credenciales ServicioCredenciales) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		permiso, _ := ctx.Operation().Metadata[metaPermiso].(string)
		if permiso == permisoPublico {
			next(ctx)
			return
		}
		if permiso == permisoServicio {
			autenticarServicio(api, ctx, next, credenciales)
			return
		}
		if permiso == "" {
			permiso = permisoAutenticado
		}

		token := extraerToken(ctx)
		if token == "" || strings.HasPrefix(token, prefijoCredencial) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Se requiere una sesión válida")
			return
		}
		sesion, err := sesiones.Autenticar(ctx.Context(), token)
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Se requiere una sesión válida")
			return
		}

		propio, _ := ctx.Operation().Metadata[metaPermitePropio].(bool)
		if permiso != permisoAutenticado && !propio && !sesion.Tiene(permiso) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Falta el permiso "+permiso)
			return
		}
		next(huma.WithContext(ctx, service.ConSesion(ctx.Context(), sesion)))
	}
}

// autenticarServicio valida la credencial de servicio de Authorization: Bearer (nunca la cookie)
// y exige que sea del {servicio} de la ruta. Un servicio que no existe también da 403, así la
// respuesta no revela qué servicios hay
func autenticarServicio(api huma.API, ctx huma.Context, next func(huma.Context), credenciales ServicioCredenciales) {
	esquema, credencial, _ := strings.Cut(ctx.Header("Authorization"), " ")
	credencial = strings.TrimSpace(credencial)
	if !strings.EqualFold(esquema, "Bearer") || !strings.HasPrefix(credencial, prefijoCredencial) {
		_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Se requiere una credencial de servicio")
		return
	}
	servicio, err := credenciales.AutenticarServicio(ctx.Context(), credencial)
	if err != nil {
		_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "La credencial de servicio no es válida o está revocada")
		return
	}
	if ctx.Param("servicio") != servicio {
		_ = huma.WriteErr(api, ctx, http.StatusForbidden, "La credencial es de otro servicio")
		return
	}
	next(huma.WithContext(ctx, service.ConServicio(ctx.Context(), servicio)))
}

// extraerToken prefiere Authorization: Bearer y si no
// viene usa la cookie de sesión
func extraerToken(ctx huma.Context) string {
	if valor := ctx.Header("Authorization"); valor != "" {
		esquema, token, ok := strings.Cut(valor, " ")
		if ok && strings.EqualFold(esquema, "Bearer") {
			return strings.TrimSpace(token)
		}
		return ""
	}
	cookie, err := huma.ReadCookie(ctx, nombreCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// cookieSesion arma la cookie con el token, secure también en desarrollo, los
// navegadores y curl tratan http://localhost como origen seguro
func cookieSesion(token string, maxAge int) http.Cookie {
	return http.Cookie{
		Name:     nombreCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}
