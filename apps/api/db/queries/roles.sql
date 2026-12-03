-- name: ListarRoles :many
SELECT *
FROM roles
ORDER BY nombre;

-- name: ObtenerRol :one
SELECT *
FROM roles
WHERE id = $1;

-- name: BuscarRolPorNombre :one
SELECT *
FROM roles
WHERE nombre = $1;

-- name: CrearRol :exec
INSERT INTO roles (id, nombre, descripcion, creado_en, actualizado_en)
VALUES ($1, $2, $3, $4, $5);

-- name: ActualizarRol :execrows
UPDATE roles
SET nombre = $2, descripcion = $3, actualizado_en = $4
WHERE id = $1;

-- name: EliminarRol :execrows
DELETE FROM roles
WHERE id = $1;

-- name: PermisosDeRol :many
SELECT permiso
FROM rol_permisos
WHERE rol_id = $1
ORDER BY permiso;

-- name: PermisosDeRoles :many
-- Los permisos de varios roles a la vez, para listar roles
SELECT rol_id, permiso
FROM rol_permisos
WHERE rol_id = ANY(sqlc.arg(rol_ids)::uuid[])
ORDER BY rol_id, permiso;

-- name: QuitarPermisosDeRol :exec
DELETE FROM rol_permisos
WHERE rol_id = $1;

-- name: AgregarPermisosARol :exec
INSERT INTO rol_permisos (rol_id, permiso)
SELECT sqlc.arg(rol_id), unnest(sqlc.arg(permisos)::text[]);

-- name: BloquearRolPorNombre :one
-- Bloquea la fila del rol hasta el fin de la transacción, así los cambios que la piden no corren a la vez
SELECT id
FROM roles
WHERE nombre = $1
FOR UPDATE;
