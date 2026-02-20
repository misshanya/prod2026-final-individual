-- name: AddLearning :exec
INSERT INTO experiment_learnings (
    experiment_id,
    hypothesis,
    primary_metric,
    result_type,
    comment,
    tags
) VALUES (
    $1, $2, $3, $4, $5, $6
)
ON CONFLICT (experiment_id) DO UPDATE SET
    hypothesis = EXCLUDED.hypothesis,
    primary_metric = EXCLUDED.primary_metric,
    result_type = EXCLUDED.result_type,
    comment = EXCLUDED.comment,
    tags = EXCLUDED.tags;

-- name: GetLearning :one
SELECT * FROM experiment_learnings
WHERE experiment_id = $1;

-- name: SearchLearnings :many
SELECT
    l.experiment_id,
    e.name as experiment_name,
    e.flag_key,
    l.hypothesis,
    l.result_type,
    l.tags,
    l.comment,
    l.created_at
FROM experiment_learnings l
JOIN experiments e ON l.experiment_id = e.experiment_id
WHERE
    (sqlc.narg('query')::text IS NULL OR
     l.hypothesis ILIKE '%' || sqlc.narg('query') || '%' OR
     l.comment ILIKE '%' || sqlc.narg('query') || '%')
     AND (sqlc.narg('tags')::text[] IS NULL OR l.tags @> sqlc.narg('tags'))
ORDER BY l.created_at DESC
LIMIT $1 OFFSET $2;

-- name: FindSimilarExperiments :many
SELECT
    e.experiment_id,
    e.name,
    l.result_type,
    l.hypothesis
FROM experiment_learnings l
JOIN experiments e ON l.experiment_id = e.experiment_id
WHERE
    e.flag_key = @flag_key::text
    OR l.tags && @tags::text[]
ORDER BY l.created_at DESC
LIMIT 5;
