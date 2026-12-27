-- +goose Up
ALTER TABLE devices
    ADD COLUMN note VARCHAR(255) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE devices
    DROP COLUMN note;
