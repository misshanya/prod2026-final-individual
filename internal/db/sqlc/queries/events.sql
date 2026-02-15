-- name: SendExposureEvent :exec
INSERT INTO exposures (
    decision_id, subject_key, experiment_id, variant_id, metadata
) VALUES (
    $1, $2, $3, $4, $5
)
ON CONFLICT DO NOTHING;

-- name: CreateCustomEventType :one
INSERT INTO event_types (
    name, description
) VALUES (
    $1, $2
)
RETURNING *;

-- name: ListCustomEventTypes :many
SELECT * FROM event_types
LIMIT $1 OFFSET $2;

-- name: DeleteEventType :exec
DELETE FROM event_types
WHERE name = $1;

-- name: SendCustomEvent :exec
INSERT INTO custom_events (
    id, event_name, decision_id, subject_key, metadata, value
) VALUES (
    $1, $2, $3, $4, $5, $6
)
ON CONFLICT DO NOTHING;
