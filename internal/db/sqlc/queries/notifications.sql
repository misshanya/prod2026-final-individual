-- name: EnqueueNotification :exec
INSERT INTO notification_queue (
    event_type,
    payload
) VALUES (
    $1, $2
);

-- name: GetPendingNotifications :many
SELECT * FROM notification_queue WHERE status = 'pending' LIMIT 10 FOR UPDATE SKIP LOCKED;

-- name: UpdateNotificationStatus :exec
UPDATE notification_queue
SET status = $2
WHERE id = $1;

-- name: CreateNotificationChannel :one
INSERT INTO notification_channels (
    type,
    event_type,
    name,
    config,
    is_enabled
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: ListNotificationChannels :many
SELECT * FROM notification_channels
LIMIT $1 OFFSET $2;

-- name: GetAllNotificationChannels :many
SELECT * FROM notification_channels;

-- name: DeleteNotificationChannel :exec
DELETE FROM notification_channels
WHERE id = $1;
