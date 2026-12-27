-- +goose Up
ALTER TABLE devices
    ADD COLUMN deleted_at TIMESTAMPTZ NULL;

ALTER TABLE devices
    DROP CONSTRAINT uq_devices_device_group_device;

CREATE UNIQUE INDEX uq_devices_device_group_device_active
    ON devices (device_group_id, device_id)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS uq_devices_device_group_device_active;

DELETE FROM devices
WHERE deleted_at IS NOT NULL;

ALTER TABLE devices
    ADD CONSTRAINT uq_devices_device_group_device UNIQUE (device_group_id, device_id);

ALTER TABLE devices
    DROP COLUMN deleted_at;
