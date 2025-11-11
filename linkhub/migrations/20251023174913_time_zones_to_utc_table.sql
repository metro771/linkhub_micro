-- +goose Up
    ALTER TABLE links
        ALTER COLUMN expires_at TYPE TIMESTAMP WITH TIME ZONE
        USING expires_at AT TIME ZONE 'UTC';
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd

-- +goose Down
ALTER TABLE links
    ALTER COLUMN expires_at TYPE TIMESTAMP
    USING expires_at;
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
