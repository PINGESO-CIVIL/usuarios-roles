-- name: ObtenerUsuario :one
SELECT *
FROM usuarios
WHERE id = $1;

-- name: BuscarUsuarioPorCorreo :one
-- El correo se compara sin distinguir mayúsculas, igual que el índice único
SELECT *
FROM usuarios
WHERE lower(correo) = lower(sqlc.arg(correo));

-- name: ListarUsuarios :many
-- estado y correo son opcionales, si vienen vacíos no filtran
SELECT *
FROM usuarios
WHERE (sqlc.arg(estado)::text = '' OR estado = sqlc.arg(estado))
  AND (sqlc.arg(correo)::text = '' OR lower(correo) LIKE '%' || lower(sqlc.arg(correo)) || '%')
ORDER BY creado_en, correo
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desde);

-- name: ContarUsuarios :one
SELECT count(*)
FROM usuarios
WHERE (sqlc.arg(estado)::text = '' OR estado = sqlc.arg(estado))
  AND (sqlc.arg(correo)::text = '' OR lower(correo) LIKE '%' || lower(sqlc.arg(correo)) || '%');

-- name: CrearUsuario :exec
INSERT INTO usuarios (id, correo, hash_contrasena, estado, ultimo_acceso, creado_en, actualizado_en)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ActualizarUsuario :execrows
UPDATE usuarios
SET correo = $2, hash_contrasena = $3, estado = $4, ultimo_acceso = $5, actualizado_en = $6
WHERE id = $1;

-- name: RegistrarAcceso :execrows
-- Solo cambia el último acceso, para que un login no pise otros cambios del usuario
UPDATE usuarios
SET ultimo_acceso = $2
WHERE id = $1;

-- name: RolesDeUsuario :many
SELECT ur.rol_id
FROM usuario_roles ur
JOIN roles r ON r.id = ur.rol_id
WHERE ur.usuario_id = $1
ORDER BY r.nombre;

-- name: RolesDeUsuarios :many
-- Los roles de varios usuarios a la vez, para armar una página del listado
SELECT ur.usuario_id, ur.rol_id
FROM usuario_roles ur
JOIN roles r ON r.id = ur.rol_id
WHERE ur.usuario_id = ANY(sqlc.arg(usuario_ids)::uuid[])
ORDER BY ur.usuario_id, r.nombre;

-- name: QuitarRolesDeUsuario :exec
DELETE FROM usuario_roles
WHERE usuario_id = $1;

-- name: AsignarRolesAUsuario :exec
INSERT INTO usuario_roles (usuario_id, rol_id)
SELECT sqlc.arg(usuario_id), unnest(sqlc.arg(rol_ids)::uuid[]);

-- name: ContarUsuariosConRol :one
SELECT count(*)
FROM usuario_roles
WHERE rol_id = $1;

-- name: ContarUsuariosActivosConRol :one
SELECT count(*)
FROM usuario_roles ur
JOIN usuarios u ON u.id = ur.usuario_id
WHERE ur.rol_id = $1 AND u.estado = 'activo';
