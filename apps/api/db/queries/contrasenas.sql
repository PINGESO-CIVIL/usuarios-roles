-- name: CambiarContrasena :execrows
-- Solo cambia el hash de la contraseña, para que el cambio no pise un bloqueo u otro cambio
-- del usuario que ocurra al mismo tiempo
UPDATE usuarios
SET hash_contrasena = $2, actualizado_en = $3
WHERE id = $1;
