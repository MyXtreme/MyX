-- name: CreateUser :one
INSERT INTO identity.users (email, username, password_hash)
VALUES ($1, $2, $3)
RETURNING id;

-- name: RenameUser :exec
UPDATE identity.users SET username = @username, name = @name WHERE id = @id;

-- name: GetUserByEmail :one
SELECT id, email, username, name, password_hash, email_verified_at FROM identity.users
WHERE lower(email) = lower($1);

-- name: SetPasswordHash :exec
UPDATE identity.users SET password_hash = $2 WHERE id = $1;

-- name: UpgradePasswordHash :exec
-- Matches the old hash too, so it cannot undo a password reset that landed
-- in between.
UPDATE identity.users SET password_hash = @new_hash
WHERE id = @id AND password_hash = @old_hash;

-- name: MarkEmailVerified :exec
UPDATE identity.users SET email_verified_at = coalesce(email_verified_at, now())
WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO identity.auth_sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3);

-- name: GetSessionUser :one
SELECT u.id, u.email, u.username, u.name, u.email_verified_at
FROM identity.auth_sessions s
JOIN identity.users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM identity.auth_sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM identity.auth_sessions WHERE user_id = $1;

-- name: DeleteExpiredUserSessions :exec
DELETE FROM identity.auth_sessions WHERE user_id = $1 AND expires_at <= now();

-- name: CreateEmailToken :exec
INSERT INTO identity.email_tokens (token_hash, user_id, purpose, expires_at)
VALUES ($1, $2, $3, $4);

-- name: DeleteEmailTokens :exec
DELETE FROM identity.email_tokens WHERE user_id = $1 AND purpose = $2;

-- name: ConsumeEmailToken :one
DELETE FROM identity.email_tokens
WHERE token_hash = $1 AND purpose = $2 AND expires_at > now()
RETURNING user_id;

-- name: GetUser :one
SELECT id, email, email_verified_at FROM identity.users WHERE id = $1;

-- name: DeleteUser :exec
-- Every table with something about the user refers to this row, and loses its
-- own with it (ON DELETE CASCADE).
DELETE FROM identity.users WHERE id = $1;

-- name: GetUsernames :many
SELECT id, username FROM identity.users WHERE id = ANY(@ids::uuid[]);
