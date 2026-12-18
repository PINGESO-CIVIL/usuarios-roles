package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// --- Structs del contrato ---

// Servicio es un servicio que registra su catálogo de permisos
type Servicio struct {
	Codigo                string     `json:"codigo" example:"gestor-documental"`
	Nombre                string     `json:"nombre" example:"Gestor Documental"`
	Descripcion           string     `json:"descripcion" example:"Carga, consulta y auditoría de documentos"`
	PermisosActivos       int        `json:"permisos_activos" example:"2" doc:"Permisos del catálogo que no están retirados"`
	CatalogoActualizadoEn *time.Time `json:"catalogo_actualizado_en,omitempty" doc:"Último registro del catálogo; falta si nunca lo ha registrado"`
	CreadoEn              time.Time  `json:"creado_en"`
}

func aServicio(s service.ServicioRegistrado) Servicio {
	return Servicio{
		Codigo: s.Codigo, Nombre: s.Nombre, Descripcion: s.Descripcion, PermisosActivos: s.PermisosActivos,
		CatalogoActualizadoEn: s.CatalogoActualizadoEn, CreadoEn: s.CreadoEn,
	}
}

type salidaServicio struct {
	Body Servicio
}

// ListaServicios son todos los servicios
type ListaServicios struct {
	Datos []Servicio `json:"datos"`
}

type salidaListaServicios struct {
	Body ListaServicios
}

// SolicitudCrearServicio son los datos de un servicio nuevo
type SolicitudCrearServicio struct {
	Codigo      CodigoServicio `json:"codigo" doc:"Código único del servicio, con guiones. Es el de PUT /api/catalogos/{servicio}"`
	Nombre      string         `json:"nombre" minLength:"1" maxLength:"80" example:"Gestor Documental"`
	Descripcion string         `json:"descripcion,omitempty" maxLength:"200" example:"Carga, consulta y auditoría de documentos"`
}

type entradaCrearServicio struct {
	Body SolicitudCrearServicio
}

// --- Rutas ---

func registrarServicios(api huma.API, s ServicioRegistroServicios) {
	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarServicios",
		Method:      http.MethodGet,
		Path:        "/api/servicios",
		Summary:     "Lista los servicios que registran permisos",
		Tags:        []string{etiquetaServicios},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, _ *struct{}) (*salidaListaServicios, error) {
		servicios, err := s.Listar(ctx)
		if err != nil {
			return nil, traducirError(err)
		}
		salida := &salidaListaServicios{}
		salida.Body.Datos = make([]Servicio, 0, len(servicios))
		for _, sv := range servicios {
			salida.Body.Datos = append(salida.Body.Datos, aServicio(sv))
		}
		return salida, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID:   "crearServicio",
		Method:        http.MethodPost,
		Path:          "/api/servicios",
		Summary:       "Registra un servicio",
		Description:   "El servicio queda sin catálogo hasta que lo registre con su credencial.",
		Tags:          []string{etiquetaServicios},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaCrearServicio) (*salidaServicio, error) {
		sv, err := s.Crear(ctx, service.NuevoServicio{
			Codigo: string(in.Body.Codigo), Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion,
		})
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaServicio{Body: aServicio(sv)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "obtenerServicio",
		Method:      http.MethodGet,
		Path:        "/api/servicios/{servicio}",
		Summary:     "Obtiene un servicio",
		Tags:        []string{etiquetaServicios},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *EntradaServicio) (*salidaServicio, error) {
		sv, err := s.Obtener(ctx, in.Servicio)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaServicio{Body: aServicio(sv)}, nil
	})

	registrarCredenciales(api, s)
}
