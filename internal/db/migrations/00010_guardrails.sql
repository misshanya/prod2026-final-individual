-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS guardrails (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL,
    metric_id UUID NOT NULL REFERENCES metrics(id) ON DELETE CASCADE,
    threshold DOUBLE PRECISION NOT NULL,
    threshold_type TEXT NOT NULL DEFAULT 'upper', -- upper или lower
    window_seconds INT NOT NULL DEFAULT 600,
    action TEXT NOT NULL DEFAULT 'PAUSE' -- PAUSE или ROLLBACK
);
CREATE INDEX idx_guardrails_exp_id ON guardrails(experiment_id);

CREATE TABLE IF NOT EXISTS guardrail_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    guardrail_id UUID NOT NULL REFERENCES guardrails(id) ON DELETE CASCADE,
    experiment_id UUID NOT NULL,
    metric_value DOUBLE PRECISION NOT NULL,
    threshold_value DOUBLE PRECISION NOT NULL,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS guardrail_logs;
DROP TABLE IF EXISTS guardrails;
-- +goose StatementEnd
