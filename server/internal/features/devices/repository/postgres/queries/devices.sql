-- name: GetDevicesByDeviceGroupID :many
SELECT
    d.id,
    d.device_group_id,
    d.device_id,
    d.note,
    d.status,
    d.last_heartbeat_at,
    d.created_at
FROM devices AS d
INNER JOIN device_groups AS dg ON dg.id = d.device_group_id
INNER JOIN workspace_members AS m ON m.workspace_id = dg.workspace_id
WHERE
    d.device_group_id = $1
    AND dg.workspace_id = $2
    AND m.user_id = $3
    AND d.deleted_at IS NULL
ORDER BY d.created_at ASC, d.id ASC;

-- name: UpdateDeviceNote :one
UPDATE devices d
SET note = $1
FROM device_groups AS dg, workspace_members AS m
WHERE
    d.device_group_id = dg.id
    AND dg.workspace_id = m.workspace_id
    AND d.id = $2
    AND d.device_group_id = $3
    AND dg.workspace_id = $4
    AND m.user_id = $5
    AND d.deleted_at IS NULL
RETURNING d.id, d.device_group_id, d.device_id, d.note, d.status, d.last_heartbeat_at, d.created_at;

-- name: DeleteDevice :execrows
UPDATE devices d
SET deleted_at = CURRENT_TIMESTAMP
FROM device_groups AS dg, workspace_members AS m
WHERE
    d.device_group_id = dg.id
    AND dg.workspace_id = m.workspace_id
    AND d.id = $1
    AND d.device_group_id = $2
    AND dg.workspace_id = $3
    AND m.user_id = $4
    AND d.deleted_at IS NULL;

-- name: UpsertDeviceStatuses :exec
INSERT INTO devices (device_group_id, device_id, status, last_heartbeat_at)
SELECT
    @device_group_id::BIGINT,
    v.device_id,
    v.status,
    CASE WHEN v.status = 'online' THEN CURRENT_TIMESTAMP ELSE NULL END
FROM
    JSONB_TO_RECORDSET(@items::JSONB)
        AS v (
            device_id UUID,
            status VARCHAR(16)
        )
ON CONFLICT (device_group_id, device_id) WHERE deleted_at IS NULL DO UPDATE
    SET
        status = EXCLUDED.status,
        last_heartbeat_at = CASE
            WHEN EXCLUDED.status = 'online' THEN CURRENT_TIMESTAMP
            ELSE devices.last_heartbeat_at
        END;

-- name: LockStaleOnlineDevices :many
SELECT id
FROM devices
WHERE
    status = 'online'
    AND last_heartbeat_at < CURRENT_TIMESTAMP - INTERVAL '3 minutes'
    AND deleted_at IS NULL
FOR UPDATE SKIP LOCKED;

-- name: MarkDevicesOffline :execrows
UPDATE devices
SET status = 'offline'
WHERE
    id = ANY(@ids::BIGINT[])
    AND deleted_at IS NULL;

-- name: DeleteBindingsForDevice :exec
WITH removed AS (
    UPDATE device_rule_groups
    SET deleted_at = CURRENT_TIMESTAMP
    WHERE
        device_id = $1
        AND deleted_at IS NULL
)

UPDATE device_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_rules.device_id = $1
    AND device_rules.deleted_at IS NULL;
