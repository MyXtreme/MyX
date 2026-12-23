-- name: CreateUser :one
INSERT INTO identity.users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, created_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash FROM identity.users
WHERE lower(email) = lower($1);