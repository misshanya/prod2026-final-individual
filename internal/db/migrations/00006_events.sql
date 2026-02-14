-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS event_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL, -- что-то в духе button_clicked
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- отдельная таблица под показы
CREATE TABLE IF NOT EXISTS exposures (
    decision_id UUID PRIMARY KEY,
    subject_key TEXT NOT NULL,
    experiment_id UUID, -- вариант может быть дефолтным вне эксперимента, поэтому он может быть null
    variant_id UUID, -- аналогично
    metadata JSONB,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_exposures_exp_id ON exposures(experiment_id);
CREATE INDEX idx_exposures_subject_key ON exposures(subject_key);

-- отдельная таблица под кастомные события
CREATE TABLE IF NOT EXISTS custom_events (
    id UUID PRIMARY KEY,
    event_name TEXT NOT NULL REFERENCES event_types(name),
    decision_id UUID NOT NULL,
    subject_key TEXT NOT NULL,
    metadata JSONB,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_custom_events_decision_id ON custom_events(decision_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_custom_events_decision_id;
DROP TABLE IF EXISTS custom_events;

DROP INDEX IF EXISTS idx_exposures_subject_key;
DROP INDEX IF EXISTS idx_exposures_exp_id;

DROP TABLE IF EXISTS exposures;

DROP TABLE IF EXISTS event_types;
-- +goose StatementEnd
