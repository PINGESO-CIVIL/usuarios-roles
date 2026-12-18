package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// --- Structs del contrato ---

// Endpoint es una operación HTTP de un servicio que exige el permiso
type Endpoint struct {
	Metodo string `json:"metodo" enum:"GET,POST,PUT,PATCH,DELETE" example:"GET"`
	Ruta   string `json:"ruta" minLength:"1" maxLength:"200" pattern:"^/[^\\s]*$" patternDescription:"La ruta empieza con / y no lleva espacios: /api/documentos/{id}" example:"/api/documentos/{id}"`
}

func aEndpoints(endpoints []service.Endpoint) []Endpoint {
	resultado := make([]Endpoint, 0, len(endpoints))
	for _, e := range endpoints {
		resultado = append(resultado, Endpoint{Metodo: e.Metodo, Ruta: e.Ruta})
	}
	return resultado
}

// PermisoCatalogo es un permiso registrado por un servicio
type PermisoCatalogo struct {
	Codigo      string     `json:"codigo" example:"documentos:leer"`
	Descripcion string     `json:"descripcion" example:"Listar y descargar documentos"`
	Endpoints   []Endpoint `json:"endpoints" example:"[{\"metodo\":\"GET\",\"ruta\":\"/api/documentos\"}]"`
	Estado      string     `json:"estado" enum:"activo,retirado" doc:"Un permiso retirado sigue en los roles que ya lo tienen, pero no se puede agregar a un rol"`
	RetiradoEn  *time.Time `json:"retirado_en,omitempty" doc:"Falta si el permiso está activo"`
}

func aPermisosCatalogo(permisos []service.PermisoCatalogo) []PermisoCatalogo {
	resultado := make([]PermisoCatalogo, 0, len(permisos))
	for _, p := range permisos {
		resultado = append(resultado, PermisoCatalogo{
			Codigo: p.Codigo, Descripcion: p.Descripcion, Endpoints: aEndpoints(p.Endpoints),
			Estado: string(p.Estado), RetiradoEn: p.RetiradoEn,
		})
	}
	return resultado
}

// CatalogoServicio son los permisos de un servicio
type CatalogoServicio struct {
	Servicio      ServicioResumen   `json:"servicio"`
	ActualizadoEn *time.Time        `json:"actualizado_en,omitempty" doc:"Último registro; falta si el servicio nunca registró su catálogo"`
	Permisos      []PermisoCatalogo `json:"permisos"`
}

func aCatalogoServicio(c service.CatalogoServicio) CatalogoServicio {
	return CatalogoServicio{
		Servicio:      ServicioResumen{Codigo: c.Servicio.Codigo, Nombre: c.Servicio.Nombre},
		ActualizadoEn: c.ActualizadoEn, Permisos: aPermisosCatalogo(c.Permisos),
	}
}

type salidaCatalogoServicio struct {
	Body CatalogoServicio
}

// ListaCatalogos son los catálogos de varios servicios
type ListaCatalogos struct {
	Datos []CatalogoServicio `json:"datos"`
}

type salidaListaCatalogos struct {
	Body ListaCatalogos
}

type entradaListarCatalogos struct {
	Producto string `query:"producto" pattern:"^[a-z][a-z0-9_]{2,39}$" patternDescription:"El código de producto usa minúsculas, números y guion bajo, de 3 a 40 caracteres: gestor_documental" doc:"Solo los servicios que usa este producto"`
}

// PermisoDeclarado es un permiso tal como lo declara el servicio
type PermisoDeclarado struct {
	Codigo      CodigoPermiso `json:"codigo" doc:"Único entre todos los servicios: si otro servicio ya lo registró, 409"`
	Descripcion string        `json:"descripcion" minLength:"1" maxLength:"200" example:"Listar y descargar documentos"`
	Endpoints   []Endpoint    `json:"endpoints" minItems:"1" maxItems:"50" example:"[{\"metodo\":\"GET\",\"ruta\":\"/api/documentos\"}]" doc:"Operaciones del servicio que exigen el permiso"`
}

// SolicitudCatalogo es el catálogo completo de un servicio: reemplaza al anterior
type SolicitudCatalogo struct {
	Permisos []PermisoDeclarado `json:"permisos" maxItems:"200" doc:"Lista completa. Los permisos que faltan quedan retirados; una lista vacía los retira todos"`
}

type entradaRegistrarCatalogo struct {
	EntradaServicio
	IdempotencyKey string `header:"Idempotency-Key" maxLength:"128" pattern:"^[A-Za-z0-9_-]{1,128}$" patternDescription:"La Idempotency-Key usa letras, números, guion y guion bajo, hasta 128 caracteres: 3f2a9c1e-ci-412" doc:"Opcional. La misma clave con el mismo catálogo devuelve la misma respuesta; con otro catálogo, 422"`
	Body           SolicitudCatalogo
}

// ResultadoCatalogo es el catálogo que quedó y lo que cambió
type ResultadoCatalogo struct {
	Servicio     string            `json:"servicio" example:"gestor-documental"`
	Permisos     []PermisoCatalogo `json:"permisos" doc:"Catálogo completo después del registro, retirados incluidos"`
	Agregados    []string          `json:"agregados" example:"[\"documentos:compartir\"]"`
	Actualizados []string          `json:"actualizados" example:"[]" doc:"Permisos con otra descripción o con otros endpoints"`
	Retirados    []string          `json:"retirados" example:"[]"`
	Reactivados  []string          `json:"reactivados" example:"[]" doc:"Permisos retirados que volvieron a declararse"`
}

type salidaResultadoCatalogo struct {
	Body ResultadoCatalogo
}

func aDeclarados(permisos []PermisoDeclarado) []service.PermisoDeclarado {
	resultado := make([]service.PermisoDeclarado, 0, len(permisos))
	for _, p := range permisos {
		endpoints := make([]service.Endpoint, 0, len(p.Endpoints))
		for _, e := range p.Endpoints {
			endpoints = append(endpoints, service.Endpoint{Metodo: e.Metodo, Ruta: e.Ruta})
		}
		resultado = append(resultado, service.PermisoDeclarado{
			Codigo: string(p.Codigo), Descripcion: p.Descripcion, Endpoints: endpoints,
		})
	}
	return resultado
}

// --- Rutas ---

func registrarCatalogos(api huma.API, s ServicioCatalogo) {
	huma.Register(api, deServicio(huma.Operation{
		OperationID: "registrarCatalogo",
		Method:      http.MethodPut,
		Path:        "/api/catalogos/{servicio}",
		Summary:     "Registra el catálogo completo de permisos de un servicio",
		Description: "Se llama con la credencial del servicio (`Authorization: Bearer srv_<id>_<secreto>`), nunca con un JWT " +
			"(401). Una credencial de otro servicio responde 403. Reemplaza el catálogo completo: los permisos que " +
			"faltan quedan retirados y siguen en los roles que ya los tienen. Un código que ya registró otro servicio " +
			"responde 409. Repetir el mismo catálogo no cambia nada, y con `Idempotency-Key` devuelve la misma respuesta.",
		Tags:   []string{etiquetaCatalogos},
		Errors: []int{http.StatusConflict},
	}), func(ctx context.Context, in *entradaRegistrarCatalogo) (*salidaResultadoCatalogo, error) {
		r, err := s.Registrar(ctx, service.RegistroCatalogo{
			Servicio: in.Servicio, IdempotencyKey: in.IdempotencyKey, Permisos: aDeclarados(in.Body.Permisos),
		})
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaResultadoCatalogo{Body: ResultadoCatalogo{
			Servicio: r.Servicio, Permisos: aPermisosCatalogo(r.Permisos), Agregados: r.Agregados,
			Actualizados: r.Actualizados, Retirados: r.Retirados, Reactivados: r.Reactivados,
		}}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarCatalogos",
		Method:      http.MethodGet,
		Path:        "/api/catalogos",
		Summary:     "Lista los catálogos de permisos de los servicios",
		Description: "Con `producto`, solo los de los servicios que usa ese producto: son los permisos que pueden tener sus roles.",
		Tags:        []string{etiquetaCatalogos},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaListarCatalogos) (*salidaListaCatalogos, error) {
		catalogos, err := s.Listar(ctx, in.Producto)
		if err != nil {
			return nil, traducirError(err)
		}
		salida := &salidaListaCatalogos{}
		salida.Body.Datos = make([]CatalogoServicio, 0, len(catalogos))
		for _, c := range catalogos {
			salida.Body.Datos = append(salida.Body.Datos, aCatalogoServicio(c))
		}
		return salida, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "obtenerCatalogo",
		Method:      http.MethodGet,
		Path:        "/api/catalogos/{servicio}",
		Summary:     "Obtiene el catálogo de permisos de un servicio",
		Tags:        []string{etiquetaCatalogos},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *EntradaServicio) (*salidaCatalogoServicio, error) {
		c, err := s.Obtener(ctx, in.Servicio)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaCatalogoServicio{Body: aCatalogoServicio(c)}, nil
	})
}
