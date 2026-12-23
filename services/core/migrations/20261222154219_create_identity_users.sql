-- +goose Up
CREATE SCHEMA IF NOT EXISTS identity;

CREATE TABLE identity.users (
    id            uuid         PRIMARY KEY DEFAULT uuidv7(),
    email         TEXT         NOT NULL,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_lower_key ON identity.users (lower(email));

-- +goose Down
DROP TABLE IF EXISTS identity.users;
DROP SCHEMA IF EXISTS identity;