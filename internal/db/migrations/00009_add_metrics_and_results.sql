-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS metrics (
    id  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    event_name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'binominal',
    description TEXT
);

CREATE TABLE IF NOT EXISTS experiment_metrics (
    experiment_id UUID NOT NULL,
    metric_id UUID NOT NULL REFERENCES metrics(id) ON DELETE CASCADE,
    is_primary BOOLEAN NOT NULL DEFAULT false, -- целевая ли метрика
    PRIMARY KEY (experiment_id, metric_id)
);

ALTER TABLE experiments
ADD COLUMN result_type TEXT,
ADD COLUMN winner_variant_id UUID,
ADD COLUMN result_comment TEXT,
ADD COLUMN finished_at TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE experiments
DROP COLUMN IF EXISTS result_type,
DROP COLUMN IF EXISTS winner_variant_id,
DROP COLUMN IF EXISTS result_comment,
DROP COLUMN IF EXISTS finished_at;

DROP TABLE IF EXISTS experiment_metrics;
DROP TABLE IF EXISTS metrics;
-- +goose StatementEnd
