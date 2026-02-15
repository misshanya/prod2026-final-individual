-- +goose Up
-- +goose StatementBegin
ALTER TABLE custom_events
ADD COLUMN value DOUBLE PRECISION;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE custom_events
DROP COLUMN value;
-- +goose StatementEnd
