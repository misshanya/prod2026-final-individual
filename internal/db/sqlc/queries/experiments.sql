-- name: CreateExperiment :one
INSERT INTO experiments (
    experiment_id,
    flag_key,
    name,
    status,
    version,
    traffic,
    targeting,
    owner_id
) VALUES (
    $1, $2, $3, $4, 1, $5, $6, $7
) RETURNING *;

-- name: GetLatestExperimentVersion :one
SELECT * FROM experiments
WHERE experiment_id = $1
ORDER BY version DESC
LIMIT 1;

-- name: ListExperiments :many
WITH latest_experiments AS (
    SELECT DISTINCT ON (experiment_id) * FROM experiments
    WHERE
        (sqlc.narg('flag_key')::TEXT IS NULL OR flag_key = sqlc.narg('flag_key')) AND
        (sqlc.narg('status')::TEXT IS NULL OR status = sqlc.narg('status'))
    ORDER BY experiment_id, version DESC
    LIMIT $1 OFFSET $2
)
SELECT
    le.*,
    coalesce(
        (
            SELECT jsonb_agg(v.*)
            FROM experiment_variants v
            WHERE v.experiment_id = le.id
        ),
        '[]'::jsonb
    )::jsonb AS variants
FROM latest_experiments le;

-- name: CreateNewVersion :one
INSERT INTO experiments (
    experiment_id,
    flag_key,
    name,
    status,
    version,
    traffic,
    targeting,
    owner_id
)
SELECT 
    e.experiment_id as experiment_id,
    e.flag_key as flag_key,
    COALESCE(sqlc.narg('name'), e.name) as name,
    'DRAFT' as status,
    e.version + 1 as version,
    COALESCE(sqlc.narg('traffic'), e.traffic) as traffic,
    COALESCE(sqlc.narg('targeting'), e.targeting) as targeting,
    e.owner_id as owner_id
FROM experiments e
WHERE e.experiment_id = @parent_id::uuid
ORDER BY e.version DESC
LIMIT 1
RETURNING *;

-- name: UpdateExperimentStatus :one
UPDATE experiments
SET status = $2
WHERE id = $1
RETURNING *;

-- name: DeleteExperiment :execrows
DELETE FROM experiments
WHERE experiment_id = $1;

-- name: CreateExperimentVariant :one
INSERT INTO experiment_variants (
    experiment_id,
    name,
    value,
    weight,
    is_control
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetExperimentVariants :many
SELECT * FROM experiment_variants
WHERE experiment_id = $1
ORDER BY is_control DESC, name;

-- name: LogExperimentAction :exec
INSERT INTO experiment_audit_log (experiment_id, user_id, action, comment)
VALUES ($1, $2, $3, $4);

-- name: GetExperimentActionLogComment :one
SELECT comment FROM experiment_audit_log
WHERE experiment_id = $1 AND action = 'REJECT';

-- name: GetActiveExperimentsCount :one
SELECT COUNT(DISTINCT experiment_id) FROM experiments
WHERE (status = 'RUNNING' OR status = 'PAUSED') AND flag_key = $1 AND experiment_id != $2;

-- name: FinishExperiment :one
UPDATE experiments
SET
    status = 'FINISHED',
    result_type = $2,
    winner_variant_id = $3,
    result_comment = $4,
    finished_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetVariant :one
SELECT * FROM experiment_variants
WHERE id = $1
LIMIT 1;

-- name: GetExperimentVersions :many
WITH versions AS (
        SELECT e.* FROM experiments e
        WHERE e.experiment_id = $1
        ORDER BY e.version DESC
        LIMIT $2 OFFSET $3
)
SELECT
    ve.*,
    coalesce(
            (
                SELECT jsonb_agg(v.*)
                FROM experiment_variants v
                WHERE v.experiment_id = ve.id
            ),
            '[]'::jsonb
    )::jsonb AS variants
FROM versions ve;

