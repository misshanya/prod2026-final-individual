-- name: GetExperimentReport :many
SELECT
    v.id as variant_id,
    v.name as variant_name,
    v.is_control,
    count(DISTINCT exp.decision_id) as impressions,
    count(DISTINCT ce.id) FILTER (WHERE ce.event_name = @target_event::text) as conversions,
    coalesce(sum(ce.value) FILTER (WHERE ce.event_name = @target_event::text), 0)::float8 as total_value
FROM experiment_variants v
LEFT JOIN exposures exp ON exp.variant_id = v.id
LEFT JOIN custom_events ce ON ce.decision_id = exp.decision_id
WHERE v.experiment_id = @experiment_id::uuid
    AND (exp.timestamp >= @from_ts::timestamptz OR @from_ts::timestamptz IS NULL)
    AND (exp.timestamp <= @to_ts::timestamptz OR @to_ts IS NULL)
GROUP BY v.id, v.name, v.is_control;

-- name: GetMetricsForExperiment :many
SELECT m.id, m.key, m.name, m.event_name, m.type, em.is_primary
FROM experiment_metrics em
JOIN metrics m ON em.metric_id = m.id
WHERE em.experiment_id = $1
ORDER BY em.is_primary DESC, m.name;

-- name: BindMetricToExperiment :exec
INSERT INTO experiment_metrics (experiment_id, metric_id, is_primary)
VALUES ($1, $2, $3)
ON CONFLICT (experiment_id, metric_id) DO UPDATE SET is_primary = EXCLUDED.is_primary;

-- name: GetPrimaryExperimentMetric :one
SELECT m.id, m.key, m.name, m.event_name, m.type
FROM experiment_metrics em
JOIN metrics m ON em.metric_id = m.id
WHERE em.experiment_id = $1 AND em.is_primary = true
ORDER BY m.name;

-- name: ResetMetricsForExperiment :exec
DELETE FROM experiment_metrics
WHERE experiment_id = $1;
