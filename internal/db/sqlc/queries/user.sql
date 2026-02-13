-- name: CreateUser :one
INSERT INTO users (
    email,
    password,
    role
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY created_at
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users
SET
    email = COALESCE(sqlc.narg(email), email),
    password = COALESCE(sqlc.narg(password), password),
    role = COALESCE(sqlc.narg(role), role),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: GetUserProfileWithSettings :one
SELECT
    u.id,
    u.email,
    u.password,
    u.role,
    u.created_at,
    u.updated_at,
    COALESCE(aps.min_approvals, 1)::int as min_approvals,
    COALESCE(
        array_agg(aa.approver_id) FILTER (WHERE aa.approver_id IS NOT NULL),
        '{}'::uuid[]
    )::uuid[] as approver_ids
FROM users u
    LEFT JOIN approval_settings aps ON u.id = aps.user_id
    LEFT JOIN approver_assignments aa ON u.id = aa.experimenter_id
WHERE u.id = $1
GROUP BY u.id, aps.min_approvals;
