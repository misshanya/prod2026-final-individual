-- name: CretaeMetric :one
INSERT INTO metrics (
    key, name, event_name, type, description
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetMetric :one
SELECT * FROM metrics
WHERE id = $1 LIMIT 1;

-- name: ListMetrics :many
SELECT * FROM metrics
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: DeleteMetric :exec
DELETE FROM metrics
WHERE id = $1;
