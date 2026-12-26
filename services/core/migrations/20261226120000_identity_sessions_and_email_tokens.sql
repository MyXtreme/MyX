-- +goose Up
ALTER TABLE identity.users
    ADD COLUMN name              TEXT,
    ADD COLUMN email_verified_at TIMESTAMPTZ;

UPDATE identity.users SET name = left(split_part(email, '@', 1), 40);

ALTER TABLE identity.users ALTER COLUMN name SET NOT NULL;

-- Tokens are stored as SHA-256 hashes: a leaked table signs nobody in.
CREATE TABLE identity.auth_sessions (
    token_hash BYTEA       PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX auth_sessions_user_id_idx ON identity.auth_sessions (user_id);

CREATE TABLE identity.email_tokens (
    token_hash BYTEA       PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    purpose    TEXT        NOT NULL CHECK (purpose IN ('verify-email', 'reset-password')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX email_tokens_user_id_idx ON identity.email_tokens (user_id);

-- +goose Down
DROP TABLE IF EXISTS identity.email_tokens;
DROP TABLE IF EXISTS identity.auth_sessions;
ALTER TABLE identity.users
    DROP COLUMN IF EXISTS email_verified_at,
    DROP COLUMN IF EXISTS name;
