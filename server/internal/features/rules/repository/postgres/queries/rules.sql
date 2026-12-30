-- name: ListVariablesByWorkspaceID :many
SELECT
    v.id,
    v.workspace_id,
    v.name,
    v.values,
    v.created_at,
    v.updated_at,
    (
        SELECT COUNT(*)
        FROM rule_variable_refs AS rvr
        INNER JOIN rules AS r ON r.id = rvr.rule_id
        WHERE
            rvr.variable_id = v.id
            AND r.deleted_at IS NULL
    )::BIGINT AS ref_count
FROM variables AS v
INNER JOIN workspace_members AS m ON m.workspace_id = v.workspace_id
WHERE
    v.workspace_id = $1
    AND m.user_id = $2
    AND v.deleted_at IS NULL
ORDER BY v.name ASC, v.id ASC;

-- name: GetVariablesMapByWorkspaceID :many
SELECT
    id,
    name,
    values
FROM variables
WHERE
    workspace_id = $1
    AND deleted_at IS NULL;

-- name: GetVariableByIDForUpdate :one
SELECT
    v.id,
    v.workspace_id,
    v.name,
    v.values,
    v.created_at,
    v.updated_at
FROM variables AS v
INNER JOIN workspace_members AS m ON m.workspace_id = v.workspace_id
WHERE
    v.id = $1
    AND v.workspace_id = $2
    AND m.user_id = $3
    AND v.deleted_at IS NULL
FOR UPDATE OF v;

-- name: LockVariablesByNamesForUpdate :many
SELECT
    id,
    name,
    values
FROM variables
WHERE
    workspace_id = $1
    AND name = ANY(@names::TEXT[])
    AND deleted_at IS NULL
ORDER BY id ASC
FOR UPDATE;

-- name: CreateVariable :one
INSERT INTO variables (workspace_id, name, values)
SELECT
    w.id,
    $2,
    $3
FROM workspaces AS w
INNER JOIN workspace_members AS m ON m.workspace_id = w.id
WHERE
    w.id = $1
    AND m.user_id = $4
RETURNING id, workspace_id, name, values, created_at, updated_at;

-- name: UpdateVariableValues :one
UPDATE variables
SET
    values = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $2
    AND workspace_id = $3
    AND deleted_at IS NULL
RETURNING id, workspace_id, name, values, created_at, updated_at;

-- name: DeleteVariable :execrows
UPDATE variables
SET
    deleted_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE
    id = $1
    AND workspace_id = $2
    AND deleted_at IS NULL;

-- name: ListRulesReferencingVariable :many
SELECT
    r.id,
    r.workspace_id,
    r.name,
    r.icon,
    r.is_active,
    r.schedule_id,
    r.clear_schedule,
    r.collection,
    r.action,
    r.condition_type,
    r.condition,
    r.user_or_group_sid,
    r.created_at,
    r.updated_at,
    COALESCE(
        ARRAY(
            SELECT rg.name
            FROM rule_group_rules AS rgr
            INNER JOIN rule_groups AS rg ON rg.id = rgr.rule_group_id
            WHERE
                rgr.rule_id = r.id
                AND rgr.deleted_at IS NULL
                AND rg.deleted_at IS NULL
            ORDER BY rg.name ASC
        ),
        ARRAY[]::TEXT[]
    )::TEXT[] AS group_names
FROM rule_variable_refs AS rvr
INNER JOIN rules AS r ON r.id = rvr.rule_id
WHERE
    rvr.variable_id = $1
    AND r.deleted_at IS NULL
ORDER BY r.name ASC, r.id ASC;

-- name: LockWorkspaceRuleGroupsTree :exec
SELECT PG_ADVISORY_XACT_LOCK(@workspace_id::BIGINT);

-- name: LockWorkspaceVariables :exec
SELECT PG_ADVISORY_XACT_LOCK(HASHTEXTEXTENDED('rules_vars:' || (@workspace_id::BIGINT)::TEXT, 0));

-- name: ListRuleGroupsByWorkspaceID :many
SELECT
    rg.id,
    rg.workspace_id,
    rg.parent_id,
    rg.name,
    rg.icon,
    rg.is_active,
    rg.schedule_id,
    rg.clear_schedule,
    rg.created_at,
    rg.updated_at
FROM rule_groups AS rg
INNER JOIN workspace_members AS m ON m.workspace_id = rg.workspace_id
WHERE
    rg.workspace_id = $1
    AND m.user_id = $2
    AND rg.deleted_at IS NULL
ORDER BY rg.name ASC, rg.id ASC;

-- name: GetRuleGroupTree :many
SELECT
    id,
    parent_id
FROM rule_groups
WHERE
    workspace_id = $1
    AND deleted_at IS NULL;

-- name: GetRuleGroupByID :one
SELECT
    rg.id,
    rg.workspace_id,
    rg.parent_id,
    rg.name,
    rg.icon,
    rg.is_active,
    rg.schedule_id,
    rg.clear_schedule,
    rg.created_at,
    rg.updated_at
FROM rule_groups AS rg
INNER JOIN workspace_members AS m ON m.workspace_id = rg.workspace_id
WHERE
    rg.id = $1
    AND rg.workspace_id = $2
    AND m.user_id = $3
    AND rg.deleted_at IS NULL;

-- name: CreateRuleGroup :one
INSERT INTO rule_groups (workspace_id, parent_id, name, icon, is_active, schedule_id, clear_schedule)
SELECT
    w.id,
    $2,
    $3,
    $4,
    $5,
    sqlc.narg(schedule_id),
    @clear_schedule
FROM workspaces AS w
INNER JOIN workspace_members AS m ON m.workspace_id = w.id
WHERE
    w.id = $1
    AND m.user_id = $6
RETURNING
    id,
    workspace_id,
    parent_id,
    name,
    icon,
    is_active,
    schedule_id,
    clear_schedule,
    created_at,
    updated_at;

-- name: UpdateRuleGroup :one
UPDATE rule_groups rg
SET
    parent_id = $1,
    name = $2,
    icon = $3,
    is_active = COALESCE(sqlc.narg(is_active)::BOOLEAN, rg.is_active),
    schedule_id = CASE
        WHEN @set_schedule::BOOLEAN THEN sqlc.narg(schedule_id)::BIGINT
        ELSE rg.schedule_id
    END,
    clear_schedule = CASE
        WHEN @set_schedule::BOOLEAN THEN @clear_schedule::BOOLEAN
        ELSE rg.clear_schedule
    END,
    updated_at = CURRENT_TIMESTAMP
FROM workspace_members AS m
WHERE
    rg.workspace_id = m.workspace_id
    AND rg.id = $4
    AND rg.workspace_id = $5
    AND m.user_id = $6
    AND rg.deleted_at IS NULL
RETURNING
    rg.id,
    rg.workspace_id,
    rg.parent_id,
    rg.name,
    rg.icon,
    rg.is_active,
    rg.schedule_id,
    rg.clear_schedule,
    rg.created_at,
    rg.updated_at;

-- name: DeleteRuleGroupsByIDs :execrows
UPDATE rule_groups
SET
    deleted_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE
    workspace_id = $1
    AND id = ANY(@ids::BIGINT[])
    AND deleted_at IS NULL;

-- name: DeleteRuleGroupLinksByGroupIDs :execrows
UPDATE rule_group_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_group_id = ANY(@group_ids::BIGINT[])
    AND deleted_at IS NULL;

-- name: ListRulesByWorkspaceID :many
SELECT
    r.id,
    r.workspace_id,
    r.name,
    r.icon,
    r.is_active,
    r.schedule_id,
    r.clear_schedule,
    r.collection,
    r.action,
    r.condition_type,
    r.condition,
    r.user_or_group_sid,
    r.created_at,
    r.updated_at,
    COALESCE(
        ARRAY(
            SELECT rgr.rule_group_id
            FROM rule_group_rules AS rgr
            INNER JOIN rule_groups AS rg ON rg.id = rgr.rule_group_id
            WHERE
                rgr.rule_id = r.id
                AND rgr.deleted_at IS NULL
                AND rg.deleted_at IS NULL
            ORDER BY rgr.rule_group_id ASC
        ),
        ARRAY[]::BIGINT[]
    )::BIGINT[] AS group_ids
FROM rules AS r
INNER JOIN workspace_members AS m ON m.workspace_id = r.workspace_id
WHERE
    r.workspace_id = $1
    AND m.user_id = $2
    AND r.deleted_at IS NULL
ORDER BY r.name ASC, r.id ASC;

-- name: GetRuleByID :one
SELECT
    r.id,
    r.workspace_id,
    r.name,
    r.icon,
    r.is_active,
    r.schedule_id,
    r.clear_schedule,
    r.collection,
    r.action,
    r.condition_type,
    r.condition,
    r.user_or_group_sid,
    r.created_at,
    r.updated_at,
    COALESCE(
        ARRAY(
            SELECT rgr.rule_group_id
            FROM rule_group_rules AS rgr
            INNER JOIN rule_groups AS rg ON rg.id = rgr.rule_group_id
            WHERE
                rgr.rule_id = r.id
                AND rgr.deleted_at IS NULL
                AND rg.deleted_at IS NULL
            ORDER BY rgr.rule_group_id ASC
        ),
        ARRAY[]::BIGINT[]
    )::BIGINT[] AS group_ids
FROM rules AS r
INNER JOIN workspace_members AS m ON m.workspace_id = r.workspace_id
WHERE
    r.id = $1
    AND r.workspace_id = $2
    AND m.user_id = $3
    AND r.deleted_at IS NULL;

-- name: CreateRule :one
INSERT INTO
    rules (
        workspace_id,
        name,
        icon,
        is_active,
        collection,
        action,
        condition_type,
        condition,
        user_or_group_sid,
        schedule_id,
        clear_schedule
    )
SELECT
    w.id,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    sqlc.narg(schedule_id),
    @clear_schedule
FROM workspaces AS w
INNER JOIN workspace_members AS m ON m.workspace_id = w.id
WHERE
    w.id = $1
    AND m.user_id = $10
RETURNING
    id,
    workspace_id,
    name,
    icon,
    is_active,
    schedule_id,
    clear_schedule,
    collection,
    action,
    condition_type,
    condition,
    user_or_group_sid,
    created_at,
    updated_at;

-- name: UpdateRule :one
UPDATE rules r
SET
    name = $1,
    icon = $2,
    is_active = $3,
    collection = $4,
    action = $5,
    condition_type = $6,
    condition = $7,
    user_or_group_sid = $8,
    schedule_id = CASE
        WHEN @set_schedule::BOOLEAN THEN sqlc.narg(schedule_id)::BIGINT
        ELSE r.schedule_id
    END,
    clear_schedule = CASE
        WHEN @set_schedule::BOOLEAN THEN @clear_schedule::BOOLEAN
        ELSE r.clear_schedule
    END,
    updated_at = CURRENT_TIMESTAMP
FROM workspace_members AS m
WHERE
    r.workspace_id = m.workspace_id
    AND r.id = $9
    AND r.workspace_id = $10
    AND m.user_id = $11
    AND r.deleted_at IS NULL
RETURNING
    r.id,
    r.workspace_id,
    r.name,
    r.icon,
    r.is_active,
    r.schedule_id,
    r.clear_schedule,
    r.collection,
    r.action,
    r.condition_type,
    r.condition,
    r.user_or_group_sid,
    r.created_at,
    r.updated_at;

-- name: DeleteRule :execrows
UPDATE rules r
SET
    deleted_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
FROM workspace_members AS m
WHERE
    r.workspace_id = m.workspace_id
    AND r.id = $1
    AND r.workspace_id = $2
    AND m.user_id = $3
    AND r.deleted_at IS NULL;

-- name: DeleteRuleGroupLinksByRuleID :execrows
UPDATE rule_group_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_id = $1
    AND deleted_at IS NULL;

-- name: InsertRuleGroupRuleLink :exec
INSERT INTO rule_group_rules (rule_group_id, rule_id)
VALUES ($1, $2)
ON CONFLICT (rule_group_id, rule_id) WHERE deleted_at IS NULL DO NOTHING;

-- name: DeleteRuleGroupRuleLink :execrows
UPDATE rule_group_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_group_id = $1
    AND rule_id = $2
    AND deleted_at IS NULL;

-- name: DeleteRuleVariableRefs :exec
DELETE FROM rule_variable_refs
WHERE rule_id = $1;

-- name: InsertRuleVariableRef :exec
INSERT INTO rule_variable_refs (rule_id, variable_id)
VALUES ($1, $2)
ON CONFLICT (rule_id, variable_id) DO NOTHING;

-- name: CountRuleGroupsByIDs :one
SELECT COUNT(*)::BIGINT
FROM rule_groups
WHERE
    workspace_id = $1
    AND id = ANY(@ids::BIGINT[])
    AND deleted_at IS NULL;

-- name: DeleteRuleGroupLinksNotIn :exec
UPDATE rule_group_rules
SET deleted_at = CURRENT_TIMESTAMP
WHERE
    rule_id = $1
    AND deleted_at IS NULL
    AND NOT (rule_group_id = ANY(@group_ids::BIGINT[]));

-- name: SetRuleActive :one
UPDATE rules r
SET is_active = @is_active, updated_at = CURRENT_TIMESTAMP
FROM workspace_members AS m
WHERE
    r.workspace_id = m.workspace_id
    AND r.workspace_id = @workspace_id
    AND m.user_id = @user_id
    AND r.id = @id
    AND r.deleted_at IS NULL
RETURNING r.id;

-- name: SetRuleGroupActive :one
UPDATE rule_groups rg
SET is_active = @is_active, updated_at = CURRENT_TIMESTAMP
FROM workspace_members AS m
WHERE
    rg.workspace_id = m.workspace_id
    AND rg.workspace_id = @workspace_id
    AND m.user_id = @user_id
    AND rg.id = @id
    AND rg.deleted_at IS NULL
RETURNING rg.id;
