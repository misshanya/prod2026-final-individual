-- name: GetGlobalHoldoutPercent :one
SELECT value FROM settings WHERE key = 'global_holdout_percent' LIMIT 1;