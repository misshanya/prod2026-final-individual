-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS flags (
    id TEXT PRIMARY KEY,
    default_value TEXT NOT NULL,
    datatype TEXT NOT NULL CHECK (datatype IN ('string', 'number', 'bool'))
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS flags;
-- +goose StatementEnd
