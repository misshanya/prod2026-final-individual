-- name: CreateFlag :one
INSERT INTO flags (
    id,
    default_value,
    datatype
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetFlag :one
SELECT * FROM flags
WHERE id = $1 LIMIT 1;

-- name: ListFlags :many
SELECT * FROM flags
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: UpdateFlag :one
UPDATE flags
SET
    default_value = COALESCE(sqlc.narg(default_value), default_value),
    datatype = COALESCE(sqlc.narg(datatype), datatype)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteFlag :execrows
DELETE FROM flags
WHERE id = $1;

-- name: UpdateDefaultValue :exec
UPDATE flags
SET default_value = $2
WHERE id = $1;