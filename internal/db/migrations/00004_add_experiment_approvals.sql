-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS experiment_approvals (
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    approver_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (experiment_id, approver_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS experiment_approvals;
-- +goose StatementEnd
