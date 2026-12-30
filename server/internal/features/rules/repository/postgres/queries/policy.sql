-- name: ListSchedules :many
SELECT *
FROM schedules
WHERE
    workspace_id = $1
    AND deleted_at IS NULL
ORDER BY name, id;

-- name: CreateSchedule :one
INSERT INTO schedules (workspace_id, name, timezone, windows)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateSchedule :one
UPDATE schedules
SET name = $3, timezone = $4, windows = $5
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
RETURNING *;

-- name: LockSchedule :one
SELECT id
FROM schedules
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
FOR SHARE;

-- name: DeleteSchedule :one
UPDATE schedules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
RETURNING id;

-- name: UnlinkSchedule :exec
WITH groups AS (
    UPDATE rule_groups
    SET schedule_id = NULL, updated_at = CURRENT_TIMESTAMP
    WHERE rule_groups.schedule_id = $1
),

rule_schedules AS (
    UPDATE rules
    SET schedule_id = NULL, updated_at = CURRENT_TIMESTAMP
    WHERE rules.schedule_id = $1
)

UPDATE policy_bindings
SET schedule_id = NULL
WHERE policy_bindings.schedule_id = $1;

-- name: SetGroupPolicy :one
UPDATE rule_groups
SET
    schedule_id = sqlc.narg(schedule_id),
    clear_schedule = @clear_schedule,
    updated_at = CURRENT_TIMESTAMP
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
RETURNING id;

-- name: ReadPolicyScope :one
SELECT g.id
FROM device_groups AS g
INNER JOIN workspace_members AS m ON m.workspace_id = g.workspace_id
WHERE
    g.workspace_id = @workspace_id
    AND m.user_id = @user_id
    AND g.id = @owner_id
    AND NOT @for_device::BOOLEAN
UNION ALL
SELECT d.device_group_id
FROM devices AS d
INNER JOIN device_groups AS g ON g.id = d.device_group_id
INNER JOIN workspace_members AS m ON m.workspace_id = g.workspace_id
WHERE
    g.workspace_id = @workspace_id
    AND m.user_id = @user_id
    AND d.id = @owner_id
    AND d.deleted_at IS NULL
    AND @for_device::BOOLEAN;

-- name: PolicyDeviceGroup :one
SELECT id
FROM device_groups
WHERE
    workspace_id = $1
    AND id = $2
FOR KEY SHARE;

-- name: PolicyDevice :one
SELECT d.device_group_id
FROM devices AS d
INNER JOIN device_groups AS g ON g.id = d.device_group_id
WHERE
    g.workspace_id = $1
    AND d.id = $2
    AND d.deleted_at IS NULL
FOR SHARE OF d;

-- name: PolicyRuleGroup :one
SELECT id
FROM rule_groups
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
FOR SHARE;

-- name: PolicyRule :one
SELECT id
FROM rules
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
FOR SHARE;

-- name: ListBindings :many
SELECT
    device_group_id,
    device_id,
    rule_group_id,
    rule_id,
    override,
    schedule_id,
    clear_schedule
FROM policy_bindings
WHERE
    deleted_at IS NULL
    AND (
        device_group_id = @device_group_id
        OR device_id = sqlc.narg(device_id)::BIGINT
    );

-- name: SetBinding :exec
INSERT INTO
    policy_bindings (
        device_group_id, device_id, rule_group_id, rule_id, override, schedule_id, clear_schedule
    )
VALUES (
    sqlc.narg(device_group_id),
    sqlc.narg(device_id),
    sqlc.narg(rule_group_id),
    sqlc.narg(rule_id),
    @override,
    sqlc.narg(schedule_id),
    @clear_schedule
)
ON CONFLICT (device_group_id, device_id, rule_group_id, rule_id) WHERE deleted_at IS NULL
DO UPDATE SET
    override = excluded.override,
    schedule_id = excluded.schedule_id,
    clear_schedule = excluded.clear_schedule;

-- name: RemoveBinding :exec
UPDATE policy_bindings
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    deleted_at IS NULL
    AND device_group_id IS NOT DISTINCT FROM sqlc.narg(device_group_id)::BIGINT
    AND device_id IS NOT DISTINCT FROM sqlc.narg(device_id)::BIGINT
    AND rule_group_id IS NOT DISTINCT FROM sqlc.narg(rule_group_id)::BIGINT
    AND rule_id IS NOT DISTINCT FROM sqlc.narg(rule_id)::BIGINT;

-- name: DeleteBindingsForRuleGroups :exec
UPDATE policy_bindings
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_group_id = ANY(@ids::BIGINT[])
    AND deleted_at IS NULL;

-- name: DeleteBindingsForRule :exec
UPDATE policy_bindings
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_id = @rule_id::BIGINT
    AND deleted_at IS NULL;

-- name: ResetDescendantBindings :one
-- A rule binding belongs to the rule across all memberships. Only reset
-- rules whose entire set of live memberships is inside this branch.
WITH RECURSIVE branch AS (
    SELECT g.id
    FROM rule_groups AS g
    WHERE
        g.workspace_id = @workspace_id
        AND g.id = @root_id::BIGINT
        AND g.deleted_at IS NULL
    UNION ALL
    SELECT child.id
    FROM rule_groups AS child
    INNER JOIN branch AS parent ON child.parent_id = parent.id
    WHERE
        child.workspace_id = @workspace_id
        AND child.deleted_at IS NULL
),

exclusive_rules AS (
    SELECT link.rule_id
    FROM rule_group_rules AS link
    INNER JOIN rule_groups AS g ON g.id = link.rule_group_id
    LEFT JOIN branch AS b ON b.id = g.id
    WHERE
        g.workspace_id = @workspace_id
        AND g.deleted_at IS NULL
        AND link.deleted_at IS NULL
    GROUP BY link.rule_id
    HAVING BOOL_AND(b.id IS NOT NULL)
),

reset AS (
    UPDATE policy_bindings
    SET deleted_at = CURRENT_TIMESTAMP
    WHERE
        deleted_at IS NULL
        AND (
            device_group_id = sqlc.narg(device_group_id)::BIGINT
            OR device_id = sqlc.narg(device_id)::BIGINT
        )
        AND (
            rule_group_id IN (
                SELECT b.id FROM branch AS b
                WHERE b.id <> @root_id::BIGINT
            )
            OR rule_id IN (SELECT e.rule_id FROM exclusive_rules AS e)
        )
)

SELECT b.id FROM branch AS b
WHERE b.id = @root_id::BIGINT;
