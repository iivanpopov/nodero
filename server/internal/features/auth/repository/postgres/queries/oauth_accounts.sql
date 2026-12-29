-- name: GetOAuthAccount :one
SELECT
    id,
    user_id,
    provider,
    provider_user_id,
    created_at
FROM oauth_accounts
WHERE
    provider = $1
    AND provider_user_id = $2;

-- name: CreateOAuthAccount :exec
INSERT INTO oauth_accounts (user_id, provider, provider_user_id)
VALUES ($1, $2, $3);
