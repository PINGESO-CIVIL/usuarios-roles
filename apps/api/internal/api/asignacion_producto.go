package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
)

// Asignación de roles por producto. PUT /api/usuarios/{id}/roles sigue actuando solo sobre por_defecto (D5)

type entradaRolesUsuarioProducto struct {
	EntradaProducto
	EntradaID
}

type entradaAsignarRolesProducto struct {
	EntradaProducto
	EntradaID
	Body AsignacionRoles
}

func registrarAsignacionProducto(api huma.API, s ServicioRolesProducto) {
	huma.Register(api, requiere(huma.Operation{
		OperationID: "listarRolesUsuarioProducto",
		Method:      http.MethodGet,
		Path:        "/api/productos/{producto}/usuarios/{id}/roles",
		Summary:     "Lista los roles de un usuario en un producto",
		Description: "Solo los roles de ese producto." + descripcionAlcance,
		Tags:        []string{etiquetaUsuarios},
		Errors:      []int{http.StatusNotFound},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaRolesUsuarioProducto) (*salidaRoles, error) {
		roles, err := s.RolesDeUsuario(ctx, in.Producto, in.uuid())
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaRoles{Body: RolesAsignados{Roles: aRolesResumen(roles)}}, nil
	})

	huma.Register(api, requiere(huma.Operation{
		OperationID: "asignarRolesProducto",
		Method:      http.MethodPut,
		Path:        "/api/productos/{producto}/usuarios/{id}/roles",
		Summary:     "Reemplaza los roles de un usuario en un producto",
		Description: "Reemplaza solo los roles de ese producto; los de otros productos no cambian. Un rol de otro " +
			"producto responde 422. En por_defecto debe quedar al menos un administrador activo (409)." + descripcionAlcance,
		Tags:   []string{etiquetaUsuarios},
		Errors: []int{http.StatusNotFound, http.StatusConflict},
	}, service.PermisoRolesAdministrar), func(ctx context.Context, in *entradaAsignarRolesProducto) (*salidaRoles, error) {
		roles, err := s.AsignarRoles(ctx, in.Producto, in.uuid(), aUUIDs(in.Body.Roles))
		if err != nil {
			return nil, traducirError(err)
		}
		return &salidaRoles{Body: RolesAsignados{Roles: aRolesResumen(roles)}}, nil
	})
}
