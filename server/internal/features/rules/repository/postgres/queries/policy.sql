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

group_bindings AS (
    UPDATE device_group_rule_groups
    SET schedule_id = NULL
    WHERE device_group_rule_groups.schedule_id = $1
),

group_rules AS (
    UPDATE device_group_rules
    SET schedule_id = NULL
    WHERE device_group_rules.schedule_id = $1
),

device_bindings AS (
    UPDATE device_rule_groups
    SET schedule_id = NULL
    WHERE device_rule_groups.schedule_id = $1
)

UPDATE device_rules
SET schedule_id = NULL
WHERE device_rules.schedule_id = $1;

-- name: SetGroupPolicy :one
UPDATE rule_groups
SET
    is_active = sqlc.arg(is_active)::BOOLEAN,
    schedule_id = CASE WHEN sqlc.arg(is_active)::BOOLEAN THEN sqlc.narg(schedule_id)::BIGINT ELSE NULL END,
    clear_schedule = CASE
        WHEN sqlc.arg(is_active)::BOOLEAN THEN sqlc.arg(clear_schedule)::BOOLEAN
        ELSE FALSE
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE
    workspace_id = $1
    AND id = $2
    AND deleted_at IS NULL
RETURNING id;

-- name: ReadPolicyScope :one
SELECT g.id
FROM device_groups AS g
WHERE
    g.workspace_id = @workspace_id
    AND g.id = @owner_id
    AND NOT @for_device::BOOLEAN
UNION ALL
SELECT d.device_group_id
FROM devices AS d
INNER JOIN device_groups AS g ON g.id = d.device_group_id
WHERE
    g.workspace_id = @workspace_id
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

-- name: ListGroupBindings :many
SELECT *
FROM device_group_rule_groups
WHERE
    device_group_id = $1
    AND deleted_at IS NULL;

-- name: SetGroupBinding :exec
INSERT INTO
    device_group_rule_groups (
        device_group_id, rule_group_id, override, schedule_id, clear_schedule
    )
VALUES ($1, $2, $3, sqlc.narg(schedule_id), $4)
ON CONFLICT (device_group_id, rule_group_id) WHERE deleted_at IS NULL
DO UPDATE SET
    override = excluded.override,
    schedule_id = excluded.schedule_id,
    clear_schedule = excluded.clear_schedule;

-- name: RemoveGroupBinding :exec
UPDATE device_group_rule_groups
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_group_id = $1
    AND rule_group_id = $2
    AND deleted_at IS NULL;

-- name: ListGroupRuleBindings :many
SELECT *
FROM device_group_rules
WHERE
    device_group_id = $1
    AND deleted_at IS NULL;

-- name: SetGroupRuleBinding :exec
INSERT INTO
    device_group_rules (
        device_group_id, rule_id, override, schedule_id, clear_schedule
    )
VALUES ($1, $2, $3, sqlc.narg(schedule_id), $4)
ON CONFLICT (device_group_id, rule_id) WHERE deleted_at IS NULL
DO UPDATE SET
    override = excluded.override,
    schedule_id = excluded.schedule_id,
    clear_schedule = excluded.clear_schedule;

-- name: RemoveGroupRuleBinding :exec
UPDATE device_group_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_group_id = $1
    AND rule_id = $2
    AND deleted_at IS NULL;

-- name: ListDeviceBindings :many
SELECT *
FROM device_rule_groups
WHERE
    device_id = $1
    AND deleted_at IS NULL;

-- name: SetDeviceBinding :exec
INSERT INTO
    device_rule_groups (
        device_id, rule_group_id, override, schedule_id, clear_schedule
    )
VALUES ($1, $2, $3, sqlc.narg(schedule_id), $4)
ON CONFLICT (device_id, rule_group_id) WHERE deleted_at IS NULL
DO UPDATE SET
    override = excluded.override,
    schedule_id = excluded.schedule_id,
    clear_schedule = excluded.clear_schedule;

-- name: RemoveDeviceBinding :exec
UPDATE device_rule_groups
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_id = $1
    AND rule_group_id = $2
    AND deleted_at IS NULL;

-- name: ListRuleBindings :many
SELECT *
FROM device_rules
WHERE
    device_id = $1
    AND deleted_at IS NULL;

-- name: SetRuleBinding :exec
INSERT INTO
    device_rules (
        device_id, rule_id, override, schedule_id, clear_schedule
    )
VALUES ($1, $2, $3, sqlc.narg(schedule_id), $4)
ON CONFLICT (device_id, rule_id) WHERE deleted_at IS NULL
DO UPDATE SET
    override = excluded.override,
    schedule_id = excluded.schedule_id,
    clear_schedule = excluded.clear_schedule;

-- name: RemoveRuleBinding :exec
UPDATE device_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_id = $1
    AND rule_id = $2
    AND deleted_at IS NULL;

-- name: DeleteBindingsForRuleGroups :exec
WITH removed AS (
    UPDATE device_group_rule_groups
    SET deleted_at = CURRENT_TIMESTAMP
    WHERE
        rule_group_id = ANY(@ids::BIGINT[])
        AND deleted_at IS NULL
)

UPDATE device_rule_groups
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_rule_groups.rule_group_id = ANY(@ids::BIGINT[])
    AND device_rule_groups.deleted_at IS NULL;

-- name: DeleteBindingsForRule :exec
WITH removed AS (
    UPDATE device_group_rules
    SET deleted_at = CURRENT_TIMESTAMP
    WHERE
        rule_id = $1
        AND deleted_at IS NULL
)

UPDATE device_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    device_rules.rule_id = $1
    AND device_rules.deleted_at IS NULL;
