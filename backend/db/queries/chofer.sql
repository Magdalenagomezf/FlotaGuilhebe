-- name: CreateChofer :one
INSERT INTO chofer (nombre, telefono)
VALUES ($1, $2)
RETURNING *;

-- name: ListChoferes :many
SELECT * FROM chofer
WHERE activo
ORDER BY nombre;
