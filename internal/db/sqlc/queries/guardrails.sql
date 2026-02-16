-- name: CreateGuardrail :one
INSERT INTO guardrails (experiment_id, metric_id, threshold, threshold_type, window_seconds, action)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListGuardrailsByExperimentID :many
SELECT * FROM guardrails WHERE experiment_id = $1
LIMIT $2 OFFSET $3;

-- name: DeleteGuardrail :exec
DELETE FROM guardrails WHERE id = $1;

-- name: GetActiveGuardrails :many
SELECT
    g.id as guardrail_id,
    g.experiment_id,
    g.metric_id,
    g.threshold,
    g.threshold_type,
    g.window_seconds,
    g.action,
    m.event_name,
    m.type as metric_type
FROM guardrails g
JOIN experiments e ON g.experiment_id = e.experiment_id
JOIN metrics m ON g.metric_id = m.id
WHERE e.status = 'RUNNING'
AND e.version = (SELECT MAX(version) FROM experiments ex WHERE ex.experiment_id = e.experiment_id);

-- name: LogGuardrailTrigger :exec
INSERT INTO guardrail_logs (guardrail_id, experiment_id, metric_value, threshold_value)
VALUES ($1, $2, $3, $4);

-- name: GetGuardrailLogs :many
SELECT * FROM guardrail_logs WHERE experiment_id = $1
ORDER BY triggered_at DESC
LIMIT $2 OFFSET $3;