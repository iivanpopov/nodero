-- name: IsWorkspaceMember :one
SELECT EXISTS(
    SELECT 1
    FROM workspace_members
    WHERE
        workspace_id = $1
        AND user_id = $2
);

-- name: DeviceGroupExistsForUser :one
SELECT EXISTS(
    SELECT 1
    FROM device_groups AS dg
    INNER JOIN workspace_members AS m ON m.workspace_id = dg.workspace_id
    WHERE
        dg.id = $1
        AND dg.workspace_id = $2
        AND m.user_id = $3
);

-- name: GetDeviceGroupsByWorkspaceID :many
SELECT
    dg.id,
    dg.workspace_id,
    dg.name,
    dg.created_at,
    (
        SELECT COUNT(*)
        FROM devices AS d
        WHERE
            d.device_group_id = dg.id
            AND d.deleted_at IS NULL
    )::BIGINT
        AS device_count,
    (
        SELECT COUNT(*)
        FROM api_keys AS ak
        WHERE ak.device_group_id = dg.id
    )::BIGINT AS api_key_count
FROM device_groups AS dg
INNER JOIN workspace_members AS m ON m.workspace_id = dg.workspace_id
WHERE
    dg.workspace_id = $1
    AND m.user_id = $2
ORDER BY dg.created_at ASC, dg.id ASC;

-- name: CreateDeviceGroup :one
INSERT INTO device_groups (workspace_id, name)
SELECT
    w.id,
    $2
FROM workspaces AS w
INNER JOIN workspace_members AS m ON m.workspace_id = w.id
WHERE
    w.id = $1
    AND m.user_id = $3
RETURNING id, workspace_id, name, created_at;

-- name: UpdateDeviceGroup :one
UPDATE device_groups dg
SET name = $1
FROM workspace_members AS m
WHERE
    dg.workspace_id = m.workspace_id
    AND dg.id = $2
    AND dg.workspace_id = $3
    AND m.user_id = $4
RETURNING
    dg.id,
    dg.workspace_id,
    dg.name,
    dg.created_at,
    (
        SELECT COUNT(*)
        FROM devices AS d
        WHERE
            d.device_group_id = dg.id
            AND d.deleted_at IS NULL
    )::BIGINT
        AS device_count,
    (
        SELECT COUNT(*)
        FROM api_keys AS ak
        WHERE ak.device_group_id = dg.id
    )::BIGINT AS api_key_count;

-- name: DeleteDeviceGroup :execrows
DELETE FROM device_groups dg
USING workspace_members m
WHERE
    dg.workspace_id = m.workspace_id
    AND dg.id = $1
    AND dg.workspace_id = $2
    AND m.user_id = $3;

-- name: GetAPIKeysByDeviceGroupID :many
SELECT
    ak.id,
    ak.device_group_id,
    ak.key_prefix,
    ak.note,
    ak.created_at
FROM api_keys AS ak
INNER JOIN device_groups AS dg ON dg.id = ak.device_group_id
INNER JOIN workspace_members AS m ON m.workspace_id = dg.workspace_id
WHERE
    ak.device_group_id = $1
    AND dg.workspace_id = $2
    AND m.user_id = $3
ORDER BY ak.created_at DESC, ak.id DESC;

-- name: CreateAPIKey :one
INSERT INTO api_keys (device_group_id, key_hash, key_prefix, note)
SELECT
    dg.id,
    $2,
    $3,
    $4
FROM device_groups AS dg
INNER JOIN workspace_members AS m ON m.workspace_id = dg.workspace_id
WHERE
    dg.id = $1
    AND dg.workspace_id = $5
    AND m.user_id = $6
RETURNING id, device_group_id, key_prefix, note, created_at;

-- name: GetAPIKeyByHash :one
SELECT
    id,
    device_group_id
FROM api_keys
WHERE key_hash = $1
LIMIT 1;

-- name: DeleteAPIKey :execrows
DELETE FROM api_keys ak
USING device_groups dg, workspace_members m
WHERE
    ak.device_group_id = dg.id
    AND dg.workspace_id = m.workspace_id
    AND ak.id = $1
    AND ak.device_group_id = $2
    AND dg.workspace_id = $3
    AND m.user_id = $4;
