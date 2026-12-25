-- +goose Up
ALTER TABLE devices
    ALTER COLUMN status SET DEFAULT 'offline';

-- +goose Down
ALTER TABLE devices
    ALTER COLUMN status DROP DEFAULT;
