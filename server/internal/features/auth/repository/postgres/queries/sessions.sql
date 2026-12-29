-- name: CreateSession :exec
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, $3);

-- name: UpdateSession :exec
UPDATE sessions
SET expires_at = $1, last_used_at = CURRENT_TIMESTAMP
WHERE
    id = $2
    AND expires_at > CURRENT_TIMESTAMP;

-- name: UpdateSessionLastUsedAt :exec
UPDATE sessions
SET last_used_at = CURRENT_TIMESTAMP
WHERE
    id = $1
    AND last_used_at < CURRENT_TIMESTAMP - INTERVAL '10 minutes';

-- name: GetSessionByTokenHash :one
SELECT
    id,
    user_id,
    expires_at,
    last_used_at,
    created_at
FROM sessions
WHERE
    token_hash = $1
    AND expires_at > CURRENT_TIMESTAMP;

-- name: DeleteSessionByID :exec
DELETE FROM sessions
WHERE id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE expires_at <= CURRENT_TIMESTAMP;
