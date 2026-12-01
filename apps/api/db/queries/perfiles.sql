-- name: ObtenerPerfil :one
SELECT *
FROM perfiles
WHERE usuario_id = $1;

-- name: GuardarPerfil :exec
-- Crea el perfil o lo reemplaza si ya existe
INSERT INTO perfiles (usuario_id, nombre, apellido, telefono, foto_url, atributos, actualizado_en)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (usuario_id) DO UPDATE
SET nombre = EXCLUDED.nombre,
    apellido = EXCLUDED.apellido,
    telefono = EXCLUDED.telefono,
    foto_url = EXCLUDED.foto_url,
    atributos = EXCLUDED.atributos,
    actualizado_en = EXCLUDED.actualizado_en;
