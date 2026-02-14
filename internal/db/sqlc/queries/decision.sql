-- name: GetAllFlags :many
SELECT id, default_value, datatype
FROM flags;

-- name: GetActiveExperiments :many
SELECT id, experiment_id, flag_key, traffic, name, targeting
FROM experiments
WHERE status = 'RUNNING';

-- name: GetVariantsForActiveExperiments :many
SELECT v.id, v.experiment_id, v.name, v.value, v.weight, v.is_control
FROM experiment_variants v
JOIN experiments e ON v.experiment_id = e.id
WHERE e.status = 'RUNNING'
ORDER BY v.experiment_id, v.weight DESC;
