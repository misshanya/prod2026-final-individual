-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS experiment_learnings (
    experiment_id UUID PRIMARY KEY,
    hypothesis TEXT NOT NULL,
    primary_metric TEXT NOT NULL,
    result_type TEXT NOT NULL,
    comment TEXT NOT NULL,
    tags TEXT[],
    created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_learnings_tags ON experiment_learnings USING GIN (tags);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS experiment_learnings;
-- +goose StatementEnd
