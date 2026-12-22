-- +goose Up
-- +goose StatementBegin
ALTER TABLE tasks
ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks
DROP COLUMN updated_at,
DROP COLUMN created_at;
-- +goose StatementEnd
