-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS experiments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL,
    flag_key TEXT NOT NULL REFERENCES flags(id),
    owner_id UUID NOT NULL REFERENCES users(id),
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    version INT NOT NULL DEFAULT 1,
    traffic SMALLINT NOT NULL
);

CREATE TABLE IF NOT EXISTS experiment_variants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    value TEXT NOT NULL,
    weight SMALLINT NOT NULL,
    is_control BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_experiments_experiment_id ON experiments(experiment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS experiment_variants;
DROP TABLE IF EXISTS experiments;
-- +goose StatementEnd
