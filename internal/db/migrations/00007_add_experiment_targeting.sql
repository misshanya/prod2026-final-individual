-- +goose Up
-- +goose StatementBegin
ALTER TABLE experiments
ADD COLUMN targeting TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE experiments
DROP COLUMN targeting;
-- +goose StatementEnd
