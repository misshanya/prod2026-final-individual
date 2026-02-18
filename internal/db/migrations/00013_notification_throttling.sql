-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS notification_throttling(
    fingerprint TEXT PRIMARY KEY,
    last_sent_at TIMESTAMPTZ NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notification_throttling;
-- +goose StatementEnd
