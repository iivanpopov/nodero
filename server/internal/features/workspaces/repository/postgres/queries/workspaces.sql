-- name: CreateWorkspace :one
INSERT INTO workspaces (name)
VALUES ($1)
RETURNING id, name, created_at;

-- name: CreateWorkspaceMember :one
INSERT INTO workspace_members (workspace_id, user_id, role)
VALUES ($1, $2, $3)
RETURNING id, workspace_id, user_id, role, created_at;

-- name: IsWorkspaceMember :one
SELECT EXISTS(
    SELECT 1
    FROM workspace_members
    WHERE
        workspace_id = $1
        AND user_id = $2
);

-- name: GetWorkspacesByUserID :many
SELECT
    w.id,
    w.name,
    w.created_at
FROM workspaces AS w
INNER JOIN workspace_members AS m ON m.workspace_id = w.id
WHERE m.user_id = $1;

-- name: LockUserForWorkspaceCreate :exec
SELECT id
FROM users
WHERE id = $1
FOR UPDATE;

-- name: CountWorkspacesByUserID :one
SELECT COUNT(*)
FROM workspace_members
WHERE
    user_id = $1
    AND role = 'owner';

-- name: DeleteWorkspace :execrows
DELETE FROM workspaces w
USING workspace_members m
WHERE
    w.id = m.workspace_id
    AND w.id = $1
    AND m.user_id = $2
    AND m.role = 'owner';

-- name: UpdateWorkspace :one
UPDATE workspaces w
SET name = $1
FROM workspace_members AS m
WHERE
    w.id = m.workspace_id
    AND w.id = $2
    AND m.user_id = $3
    AND m.role = 'owner'
RETURNING w.id, w.name, w.created_at;
