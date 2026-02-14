-- name: SendExposureEvent :exec
INSERT INTO exposures (
    decision_id, subject_key, experiment_id, variant_id, metadata
) VALUES (
    $1, $2, $3, $4, $5
);

-- name: CreateCustomEventType :one
INSERT INTO event_types (
    name, description
) VALUES (
    $1, $2
)
RETURNING *;

-- name: SendCustomEvent :exec
INSERT INTO custom_events (
    id, event_name, decision_id, subject_key, metadata
) VALUES (
    $1, $2, $3, $4, $5
);
