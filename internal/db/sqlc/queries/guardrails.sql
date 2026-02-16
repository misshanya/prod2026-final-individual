-- name: CreateGuardrail :one
INSERT INTO guardrails (experiment_id, metric_id, threshold, threshold_type, window_seconds, action)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
