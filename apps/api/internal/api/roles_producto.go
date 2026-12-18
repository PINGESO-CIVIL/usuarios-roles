package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// Roles de un producto (E7 y E9). Con un token de por_defecto se administran los roles de
// cualquier producto; con el de otro producto, solo los de ese (403). El alcance llega en M3 y M4

const descripcionAlcance = " Con un token de por_defecto vale para cualquier producto; con el de otro producto, solo para ese (403)."

type entradaRolProducto struct {
	EntradaProducto
	EntradaID
}

type entradaCrearRolProducto struct {
	EntradaProducto
	Body SolicitudCrearRol
}

type entradaActualizarRolProducto struct {
	EntradaProducto
	EntradaID
	Body CambiosRol
}

func registrarRolesProducto(api huma.API, s ServicioRolesProducto) {
	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarRolesProducto",
		Method:      http.MethodGet,
		Path:        "/api/productos/{producto}/roles",
		Summary:     "Lista los roles de un producto",
		Description: "En por_defecto son los mismos de GET /api/roles." + descripcionAlcance,
		Tags:        []string{etiquetaRoles},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *EntradaProducto) (*salidaListaRoles, error) {
		roles, err := s.Listar(ctx, in.Producto)
		if err != nil {
			return nil, traducirError(err)
		}
		salida := &salidaListaRoles{}
		salida.Body.Datos = make([]Rol, 0, len(roles))
		for _, r := range roles {
			salida.Body.Datos = append(salida.Body.Datos, aRolDe(in.Producto, r))
		}
		return salida, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "crearRolProducto",
		Method:      http.MethodPost,
		Path:        "/api/productos/{producto}/roles",
		Summary:     "Crea un rol en un producto",
		Description: "Fuera de por_defecto, cada permiso tiene que estar activo en el catálogo de un servicio del " +
			"producto (422). En por_defecto se acepta cualquier permiso con formato válido. El nombre es único " +
			"dentro del producto (409)." + descripcionAlcance,
		Tags:          []string{etiquetaRoles},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaCrearRolProducto) (*salidaRol, error) {
		r, err := s.Crear(ctx, in.Producto, service.NuevoRol{
			Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion, Permisos: aTextos(in.Body.Permisos),
		})
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaRol{Body: aRolDe(in.Producto, r)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "obtenerRolProducto",
		Method:      http.MethodGet,
		Path:        "/api/productos/{producto}/roles/{id}",
		Summary:     "Obtiene un rol de un producto",
		Description: "Un rol de otro producto responde 404." + descripcionAlcance,
		Tags:        []string{etiquetaRoles},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaRolProducto) (*salidaRol, error) {
		r, err := s.Obtener(ctx, in.Producto, in.uuid())
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaRol{Body: aRolDe(in.Producto, r)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "actualizarRolProducto",
		Method:      http.MethodPatch,
		Path:        "/api/productos/{producto}/roles/{id}",
		Summary:     "Cambia la descripción o los permisos de un rol de un producto",
		Description: "Los permisos nuevos se validan como al crear el rol; los retirados que el rol ya tenía se pueden " +
			"conservar. El rol administrador de por_defecto está protegido (409)." + descripcionAlcance,
		Tags:   []string{etiquetaRoles},
		Errors: []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaActualizarRolProducto) (*salidaRol, error) {
		cambios := service.CambiosRol{Descripcion: in.Body.Descripcion}
		if in.Body.Permisos != nil {
			permisos := aTextos(*in.Body.Permisos)
			cambios.Permisos = &permisos
		}
		r, err := s.Actualizar(ctx, in.Producto, in.uuid(), cambios)
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaRol{Body: aRolDe(in.Producto, r)}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID:   "eliminarRolProducto",
		Method:        http.MethodDelete,
		Path:          "/api/productos/{producto}/roles/{id}",
		Summary:       "Elimina un rol de un producto que no esté asignado",
		Description:   "Si algún usuario tiene el rol, o es el administrador de por_defecto, responde 409." + descripcionAlcance,
		Tags:          []string{etiquetaRoles},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaRolProducto) (*struct{}, error) {
		if err := s.Eliminar(ctx, in.Producto, in.uuid()); err != nil {
			return nil, traducirError(err)
		}
		return nil, nil
	})

	registrarAsignacionProducto(api, s)
}
