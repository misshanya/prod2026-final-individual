-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS notification_channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL, -- telegram, slack
    event_type TEXT NOT NULL, -- на какие события подписан канал, например experiment_finished
    name TEXT NOT NULL,
    config JSONB NOT NULL, -- например для телеги это будет токен и чат
    is_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notification_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type TEXT NOT NULL,
    payload TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, processing, sent, failed
    created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_notif_queue_status ON notification_queue(status) WHERE status = 'pending';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_notif_queue_status;
DROP TABLE IF EXISTS notification_queue;
DROP TABLE IF EXISTS notification_channels;
-- +goose StatementEnd
