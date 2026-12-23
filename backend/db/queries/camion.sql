-- name: CreateCamion :one
INSERT INTO camion (
    patente, marca, modelo, anio, tiene_odometro, km_promedio_mensual,
    sale_de_provincia, es_reemplazo, tarjeta_verde, chofer_habitual_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetCamion :one
SELECT * FROM camion
WHERE id = $1;

-- name: ListCamiones :many
SELECT * FROM camion
WHERE activo
ORDER BY patente;
