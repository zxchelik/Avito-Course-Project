-- +goose Up
-- +goose StatementBegin
ALTER TABLE delivery
    ALTER COLUMN assigned_at TYPE TIMESTAMPTZ USING assigned_at AT TIME ZONE 'UTC',
    ALTER COLUMN deadline TYPE TIMESTAMPTZ USING deadline AT TIME ZONE 'UTC';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE delivery
    ALTER COLUMN assigned_at TYPE TIMESTAMP USING assigned_at AT TIME ZONE 'UTC',
    ALTER COLUMN deadline TYPE TIMESTAMP USING deadline AT TIME ZONE 'UTC';
-- +goose StatementEnd
