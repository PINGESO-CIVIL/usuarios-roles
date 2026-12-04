package api

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// CabeceraRequestID es la cabecera que identifica una petición entre servicios
const CabeceraRequestID = "X-Request-Id"

// requestIDValido acepta el X-Request-Id que asigna el gateway o el servicio que llama
// Uno con otros caracteres o demasiado largo se reemplaza por uno nuevo
var requestIDValido = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

type claveRequestID struct{}

// RequestID devuelve el id de la petición en curso, o "" fuera de una petición
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(claveRequestID{}).(string)
	return id
}

// conRegistro asigna o propaga el X-Request-Id y deja una línea de log en JSON por petición
// Solo registra el método, la ruta sin query, el estado y la duración: nunca cabeceras,
// cookies, tokens ni el body, donde viajan las contraseñas
func conRegistro(siguiente http.Handler, registro func() *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		id := r.Header.Get(CabeceraRequestID)
		if !requestIDValido.MatchString(id) {
			id = uuid.NewString()
		}
		w.Header().Set(CabeceraRequestID, id)
		ctx := context.WithValue(r.Context(), claveRequestID{}, id)

		respuesta := &respuestaRegistrada{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(respuesta, r.WithContext(ctx))

		nivel := slog.LevelInfo
		if respuesta.estado >= http.StatusInternalServerError {
			nivel = slog.LevelError
		}
		registro().LogAttrs(ctx, nivel, "petición atendida",
			slog.String("request_id", id),
			slog.String("metodo", r.Method),
			slog.String("ruta", r.URL.Path),
			slog.Int("estado", respuesta.estado),
			slog.Int64("duracion_ms", time.Since(inicio).Milliseconds()),
		)
	})
}

// respuestaRegistrada guarda el estado que se respondió para dejarlo en el log
type respuestaRegistrada struct {
	http.ResponseWriter
	estado  int
	escrita bool
}

func (r *respuestaRegistrada) WriteHeader(estado int) {
	if !r.escrita {
		r.estado = estado
		r.escrita = true
	}
	r.ResponseWriter.WriteHeader(estado)
}

func (r *respuestaRegistrada) Write(datos []byte) (int, error) {
	r.escrita = true
	return r.ResponseWriter.Write(datos)
}

// Unwrap deja que http.ResponseController llegue al ResponseWriter original
func (r *respuestaRegistrada) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
