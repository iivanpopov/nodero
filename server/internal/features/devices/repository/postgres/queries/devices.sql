-- name: GetDevicesByDeviceGroupID :many
SELECT d.id, d.device_group_id, d.device_id, d.status, d.last_heartbeat_at, d.created_at
FROM devices d
JOIN device_groups dg ON dg.id = d.device_group_id
JOIN workspace_members m ON m.workspace_id = dg.workspace_id
WHERE d.device_group_id = $1
  AND dg.workspace_id = $2
  AND m.user_id = $3
ORDER BY d.created_at ASC, d.id ASC;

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
ON CONFLICT (device_group_id, device_id) DO UPDATE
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
FOR UPDATE SKIP LOCKED;

-- name: MarkDevicesOffline :execrows
UPDATE devices
SET status = 'offline'
WHERE id = ANY(@ids::bigint[]);
