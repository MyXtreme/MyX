-- +goose Up
CREATE SCHEMA IF NOT EXISTS profile;

CREATE TABLE profile.preferences (
     user_id    uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
     key        TEXT        NOT NULL,
     value      JSONB       NOT NULL,
     updated_at TIMESTAMPTZ NOT NULL,
     PRIMARY KEY (user_id, key)
);


-- +goose Down
DROP TABLE IF EXISTS profile.preferences;
DROP SCHEMA IF EXISTS profile;
