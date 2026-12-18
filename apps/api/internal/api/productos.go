package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// --- Structs del contrato ---

// ServicioResumen es la referencia a un servicio
type ServicioResumen struct {
	Codigo string `json:"codigo" example:"gestor-documental"`
	Nombre string `json:"nombre" example:"Gestor Documental"`
}

// Producto agrupa los servicios que usa una aplicación y los roles que se arman con sus permisos
type Producto struct {
	Codigo        string            `json:"codigo" example:"gestor_documental"`
	Nombre        string            `json:"nombre" example:"Gestor Documental"`
	Descripcion   string            `json:"descripcion" example:"Aplicación del Gestor Documental"`
	Servicios     []ServicioResumen `json:"servicios" doc:"Servicios cuyos permisos pueden usar los roles del producto"`
	CreadoEn      time.Time         `json:"creado_en"`
	ActualizadoEn time.Time         `json:"actualizado_en"`
}

func aProducto(p service.Producto) Producto {
	return Producto{
		Codigo: p.Codigo, Nombre: p.Nombre, Descripcion: p.Descripcion, Servicios: aServiciosResumen(p.Servicios),
		CreadoEn: p.CreadoEn, ActualizadoEn: p.ActualizadoEn,
	}
}

func aServiciosResumen(servicios []service.ServicioResumen) []ServicioResumen {
	resultado := make([]ServicioResumen, 0, len(servicios))
	for _, s := range servicios {
		resultado = append(resultado, ServicioResumen{Codigo: s.Codigo, Nombre: s.Nombre})
	}
	return resultado
}

type salidaProducto struct {
	Body Producto
}

// ListaProductos son todos los productos
type ListaProductos struct {
	Datos []Producto `json:"datos"`
}

type salidaListaProductos struct {
	Body ListaProductos
}

// SolicitudCrearProducto son los datos de un producto nuevo
type SolicitudCrearProducto struct {
	Codigo      CodigoProducto   `json:"codigo" doc:"Código único del producto, con guion bajo. Es el que se envía al iniciar sesión"`
	Nombre      string           `json:"nombre" minLength:"1" maxLength:"80" example:"Gestor Documental"`
	Descripcion string           `json:"descripcion,omitempty" maxLength:"200" example:"Aplicación del Gestor Documental"`
	Servicios   []CodigoServicio `json:"servicios,omitempty" maxItems:"20" uniqueItems:"true" doc:"Servicios iniciales del producto"`
}

type entradaCrearProducto struct {
	Body SolicitudCrearProducto
}

// CambiosProducto son los campos editables de un producto, se envía al menos uno
type CambiosProducto struct {
	Nombre      *string `json:"nombre,omitempty" minLength:"1" maxLength:"80" example:"Gestor Documental"`
	Descripcion *string `json:"descripcion,omitempty" maxLength:"200"`
}

// TransformSchema exige al menos un campo en el contrato
func (CambiosProducto) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return conMinimoUnCampo(s)
}

type entradaActualizarProducto struct {
	EntradaProducto
	Body CambiosProducto
}

// ServiciosProducto son los servicios que usa un producto
type ServiciosProducto struct {
	Servicios []ServicioResumen `json:"servicios"`
}

type salidaServiciosProducto struct {
	Body ServiciosProducto
}

// AsignacionServicios reemplaza la lista completa de servicios de un producto
type AsignacionServicios struct {
	Servicios []CodigoServicio `json:"servicios" maxItems:"20" uniqueItems:"true" doc:"Lista completa de servicios: reemplaza la anterior"`
}

type entradaAsignarServicios struct {
	EntradaProducto
	Body AsignacionServicios
}

func aCodigos[T ~string](valores []T) []string {
	resultado := make([]string, 0, len(valores))
	for _, v := range valores {
		resultado = append(resultado, string(v))
	}
	return resultado
}

// --- Rutas ---

func registrarProductos(api huma.API, s ServicioProductos) {
	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarProductos",
		Method:      http.MethodGet,
		Path:        "/api/productos",
		Summary:     "Lista los productos",
		Tags:        []string{etiquetaProductos},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, _ *struct{}) (*salidaListaProductos, error) {
		productos, err := s.Listar(ctx)
		if err != nil {
			return nil, traducirError(err)
		}
		salida := &salidaListaProductos{}
		salida.Body.Datos = make([]Producto, 0, len(productos))
		for _, p := range productos {
			salida.Body.Datos = append(salida.Body.Datos, aProducto(p))
		}
		return salida, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID:   "crearProducto",
		Method:        http.MethodPost,
		Path:          "/api/productos",
		Summary:       "Crea un producto",
		Description:   "Un servicio inexistente en `servicios` responde 422.",
		Tags:          []string{etiquetaProductos},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaCrearProducto) (*salidaProducto, error) {
		p, err := s.Crear(ctx, service.NuevoProducto{
			Codigo: string(in.Body.Codigo), Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion,
			Servicios: aCodigos(in.Body.Servicios),
		})
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaProducto{Body: aProducto(p)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "obtenerProducto",
		Method:      http.MethodGet,
		Path:        "/api/productos/{producto}",
		Summary:     "Obtiene un producto con sus servicios",
		Description: "Con un token de por_defecto se ve cualquier producto; con el de otro producto, solo ese (403).",
		Tags:        []string{etiquetaProductos},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *EntradaProducto) (*salidaProducto, error) {
		p, err := s.Obtener(ctx, in.Producto)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaProducto{Body: aProducto(p)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "actualizarProducto",
		Method:      http.MethodPatch,
		Path:        "/api/productos/{producto}",
		Summary:     "Cambia el nombre o la descripción de un producto",
		Description: "El producto por_defecto no se modifica (409).",
		Tags:        []string{etiquetaProductos},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaActualizarProducto) (*salidaProducto, error) {
		p, err := s.Actualizar(ctx, in.Producto, service.CambiosProducto{Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion})
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaProducto{Body: aProducto(p)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID:   "eliminarProducto",
		Method:        http.MethodDelete,
		Path:          "/api/productos/{producto}",
		Summary:       "Elimina un producto sin roles",
		Description:   "Si el producto tiene roles, o es por_defecto, responde 409.",
		Tags:          []string{etiquetaProductos},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *EntradaProducto) (*struct{}, error) {
		if err := s.Eliminar(ctx, in.Producto); err != nil {
			return nil, traducirError(err)
		}
		return nil, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarServiciosProducto",
		Method:      http.MethodGet,
		Path:        "/api/productos/{producto}/servicios",
		Summary:     "Lista los servicios que usa un producto",
		Tags:        []string{etiquetaProductos},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *EntradaProducto) (*salidaServiciosProducto, error) {
		servicios, err := s.Servicios(ctx, in.Producto)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaServiciosProducto{Body: ServiciosProducto{Servicios: aServiciosResumen(servicios)}}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "asignarServiciosProducto",
		Method:      http.MethodPut,
		Path:        "/api/productos/{producto}/servicios",
		Summary:     "Reemplaza los servicios de un producto",
		Description: "Un servicio inexistente responde 422. Quitar un servicio cuyos permisos usa algún rol del " +
			"producto responde 409, igual que cambiar los servicios de por_defecto, que usa todos.",
		Tags:   []string{etiquetaProductos},
		Errors: []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoProductosAdministrar), func(ctx context.Context, in *entradaAsignarServicios) (*salidaServiciosProducto, error) {
		servicios, err := s.AsignarServicios(ctx, in.Producto, aCodigos(in.Body.Servicios))
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaServiciosProducto{Body: ServiciosProducto{Servicios: aServiciosResumen(servicios)}}, nil
	})
}
