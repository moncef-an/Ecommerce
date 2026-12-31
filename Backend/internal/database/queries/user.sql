-- name: CreateUser :exec
INSERT INTO users (
    id,
    name,
    email,
    password_hash,
    role
) VALUES (
    ?, ?, ?, ?, ?
);

-- name: GetUserByEmail :one
SELECT
    id,
    name,
    email,
    password_hash,
    role,
    created_at,
    updated_at
FROM users
WHERE email = ?
LIMIT 1;

-- name: GetUserByID :one
SELECT
    id,
    name,
    email,
    password_hash,
    role,
    created_at,
    updated_at
FROM users
WHERE id = ?
LIMIT 1;
