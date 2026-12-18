package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// --- Structs del contrato ---

// Credencial es una credencial de servicio, sin su secreto
type Credencial struct {
	ID          string     `json:"id" format:"uuid" example:"0d6f3a1c-9b8e-4f7a-a2c5-d8e1f4b7a0c3"`
	Descripcion string     `json:"descripcion" example:"CI del Gestor Documental"`
	Prefijo     string     `json:"prefijo" example:"srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3" doc:"Comienzo de la credencial, para reconocerla sin ver el secreto"`
	CreadaEn    time.Time  `json:"creada_en"`
	RevocadaEn  *time.Time `json:"revocada_en,omitempty" doc:"Falta si la credencial sigue vigente"`
	UltimoUso   *time.Time `json:"ultimo_uso,omitempty" doc:"Último registro del catálogo con esta credencial; falta si nunca se usó"`
}

func aCredencial(c service.Credencial) Credencial {
	return Credencial{
		ID: c.ID.String(), Descripcion: c.Descripcion, Prefijo: prefijoCredencial + strings.ReplaceAll(c.ID.String(), "-", ""),
		CreadaEn: c.CreadaEn, RevocadaEn: c.RevocadaEn, UltimoUso: c.UltimoUso,
	}
}

// ListaCredenciales son las credenciales de un servicio, vigentes y revocadas
type ListaCredenciales struct {
	Datos []Credencial `json:"datos"`
}

type salidaListaCredenciales struct {
	Body ListaCredenciales
}

// SolicitudCredencial pide una credencial nueva para un servicio
type SolicitudCredencial struct {
	Descripcion string `json:"descripcion,omitempty" maxLength:"200" example:"CI del Gestor Documental" doc:"Para qué o dónde se usa la credencial"`
}

type entradaEmitirCredencial struct {
	EntradaServicio
	Body SolicitudCredencial
}

// CredencialEmitida es la credencial recién creada, con el secreto completo
type CredencialEmitida struct {
	Credencial
	Secreto string `json:"secreto" example:"srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3_Jm9vYmFyLXNvbG8tZWplbXBsby1uby1lcy1zZWNyZXRv" doc:"Credencial completa para Authorization: Bearer. Se muestra solo esta vez: el servicio guarda únicamente su hash"`
}

type salidaCredencialEmitida struct {
	Body CredencialEmitida
}

type entradaRevocarCredencial struct {
	EntradaServicio
	EntradaID
}

// --- Rutas ---

func registrarCredenciales(api huma.API, s ServicioRegistroServicios) {
	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarCredenciales",
		Method:      http.MethodGet,
		Path:        "/api/servicios/{servicio}/credenciales",
		Summary:     "Lista las credenciales de un servicio, sin sus secretos",
		Tags:        []string{etiquetaServicios},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *EntradaServicio) (*salidaListaCredenciales, error) {
		credenciales, err := s.Credenciales(ctx, in.Servicio)
		if err != nil {
			return nil, traducirError(err)
		}
		salida := &salidaListaCredenciales{}
		salida.Body.Datos = make([]Credencial, 0, len(credenciales))
		for _, c := range credenciales {
			salida.Body.Datos = append(salida.Body.Datos, aCredencial(c))
		}
		return salida, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "emitirCredencial",
		Method:      http.MethodPost,
		Path:        "/api/servicios/{servicio}/credenciales",
		Summary:     "Emite una credencial para que el servicio registre su catálogo",
		Description: "El secreto viene solo en esta respuesta. La credencial sirve únicamente para " +
			"PUT /api/catalogos/{servicio} de este servicio. Un servicio puede tener varias vigentes, para rotarlas sin cortes.",
		Tags:          []string{etiquetaServicios},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusNotFound},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaEmitirCredencial) (*salidaCredencialEmitida, error) {
		c, err := s.EmitirCredencial(ctx, in.Servicio, in.Body.Descripcion)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaCredencialEmitida{Body: CredencialEmitida{Credencial: aCredencial(c.Credencial), Secreto: c.Secreto}}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID:   "revocarCredencial",
		Method:        http.MethodDelete,
		Path:          "/api/servicios/{servicio}/credenciales/{id}",
		Summary:       "Revoca una credencial de servicio",
		Description:   "Desde ese momento la credencial responde 401. Revocar una credencial ya revocada no falla.",
		Tags:          []string{etiquetaServicios},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaRevocarCredencial) (*struct{}, error) {
		if err := s.RevocarCredencial(ctx, in.Servicio, in.uuid()); err != nil {
			return nil, traducirError(err)
		}
		return nil, nil
	})
}
