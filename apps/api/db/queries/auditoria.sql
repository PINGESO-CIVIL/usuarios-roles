-- name: RegistrarAuditoria :exec
INSERT INTO auditoria (actor_id, accion, recurso, recurso_id, detalle)
VALUES ($1, $2, $3, $4, $5);

-- name: ListarAuditoriaDeRecurso :many
SELECT id, ocurrido_en, actor_id, accion, recurso, recurso_id, detalle
FROM auditoria
WHERE recurso = $1 AND recurso_id = $2
ORDER BY id;
