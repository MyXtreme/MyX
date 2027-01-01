-- +goose Up
-- The only name others see. Names and emails are private, so an account from
-- before gets a username that gives neither away, and its user can change it.
ALTER TABLE identity.users ADD COLUMN username TEXT;

UPDATE identity.users SET username = 'user_' || left(md5(id::text), 12);

ALTER TABLE identity.users
    ALTER COLUMN username SET NOT NULL,
    ALTER COLUMN name SET DEFAULT ''; -- optional from now on: '' is none

CREATE UNIQUE INDEX users_username_lower_key ON identity.users (lower(username));

-- +goose Down
ALTER TABLE identity.users
    ALTER COLUMN name DROP DEFAULT,
    DROP COLUMN IF EXISTS username;
