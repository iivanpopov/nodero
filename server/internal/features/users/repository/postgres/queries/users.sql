-- name: GetUserByEmail :one
SELECT
    id,
    email,
    created_at
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT
    id,
    email,
    created_at
FROM users
WHERE id = $1;

-- name: UserExistsByEmail :one
SELECT EXISTS(
    SELECT 1
    FROM users
    WHERE email = $1
);

-- name: CreateUser :one
INSERT INTO users (email)
VALUES ($1)
RETURNING id;
