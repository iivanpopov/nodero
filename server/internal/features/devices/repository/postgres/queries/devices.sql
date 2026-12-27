-- name: GetDevicesByDeviceGroupID :many
SELECT d.id, d.device_group_id, d.device_id, d.note, d.status, d.last_heartbeat_at, d.created_at
FROM devices d
JOIN device_groups dg ON dg.id = d.device_group_id
JOIN workspace_members m ON m.workspace_id = dg.workspace_id
WHERE d.device_group_id = $1
  AND dg.workspace_id = $2
  AND m.user_id = $3
  AND d.deleted_at IS NULL
ORDER BY d.created_at ASC, d.id ASC;

-- name: UpdateDeviceNote :one
UPDATE devices d
SET note = $1
FROM device_groups dg, workspace_members m
WHERE d.device_group_id = dg.id
  AND dg.workspace_id = m.workspace_id
  AND d.id = $2
  AND d.device_group_id = $3
  AND dg.workspace_id = $4
  AND m.user_id = $5
  AND d.deleted_at IS NULL
RETURNING d.id, d.device_group_id, d.device_id, d.note, d.status, d.last_heartbeat_at, d.created_at;

-- name: DeleteDevice :execrows
UPDATE devices d
SET deleted_at = NOW()
FROM device_groups dg, workspace_members m
WHERE d.device_group_id = dg.id
  AND dg.workspace_id = m.workspace_id
  AND d.id = $1
  AND d.device_group_id = $2
  AND dg.workspace_id = $3
  AND m.user_id = $4
  AND d.deleted_at IS NULL;

-- name: UpsertDeviceStatuses :exec
INSERT INTO devices (device_group_id, device_id, status, last_heartbeat_at)
SELECT
    @device_group_id::bigint,
    v.device_id,
    v.status,
    CASE WHEN v.status = 'online' THEN NOW() ELSE NULL END
FROM jsonb_to_recordset(@items::jsonb) AS v (
    device_id UUID,
    status    VARCHAR(16)
)
ON CONFLICT (device_group_id, device_id) WHERE deleted_at IS NULL DO UPDATE
SET
    status = EXCLUDED.status,
    last_heartbeat_at = CASE
        WHEN EXCLUDED.status = 'online' THEN NOW()
        ELSE devices.last_heartbeat_at
    END;

-- name: LockStaleOnlineDevices :many
SELECT id
FROM devices
WHERE status = 'online'
  AND last_heartbeat_at < NOW() - INTERVAL '3 minutes'
  AND deleted_at IS NULL
FOR UPDATE SKIP LOCKED;

-- name: MarkDevicesOffline :execrows
UPDATE devices
SET status = 'offline'
WHERE id = ANY(@ids::bigint[])
  AND deleted_at IS NULL;
