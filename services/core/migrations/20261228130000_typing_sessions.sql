-- +goose Up
CREATE SCHEMA IF NOT EXISTS typing;

-- One row per run. The key log lives in session_raw, so lists never load it.
CREATE TABLE typing.sessions (
    id          uuid        PRIMARY KEY, -- made by the client: sending a run twice stores it once
    user_id     uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    finished_at TIMESTAMPTZ NOT NULL,    -- by the client's clock, never later than created_at
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    activity    TEXT        NOT NULL,
    complete_on TEXT        NOT NULL CHECK (complete_on IN ('timeEnd', 'textEnd')),
    amount      INTEGER     NOT NULL,    -- seconds or words, as complete_on says
    punctuation BOOLEAN     NOT NULL,
    numbers     BOOLEAN     NOT NULL,
    uppercase   BOOLEAN     NOT NULL,
    verdict     TEXT        NOT NULL CHECK (verdict IN ('accepted', 'flagged')),
    flags       TEXT[]      NOT NULL,    -- the plausibility rules that fired, to tune them later
    metrics     JSONB       NOT NULL
);

CREATE INDEX sessions_history_idx ON typing.sessions (user_id, finished_at DESC, id DESC);

CREATE TABLE typing.session_raw (
    session_id uuid  PRIMARY KEY REFERENCES typing.sessions (id) ON DELETE CASCADE,
    record     BYTEA NOT NULL -- the TypingSession as gzipped JSON
);

-- Already compressed, so Postgres should not try again.
ALTER TABLE typing.session_raw ALTER COLUMN record SET STORAGE EXTERNAL;

-- The fastest accepted run of each mode.
CREATE TABLE typing.personal_bests (
    user_id     uuid             NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    activity    TEXT             NOT NULL,
    complete_on TEXT             NOT NULL,
    amount      INTEGER          NOT NULL,
    punctuation BOOLEAN          NOT NULL,
    numbers     BOOLEAN          NOT NULL,
    uppercase   BOOLEAN          NOT NULL,
    wpm         DOUBLE PRECISION NOT NULL,
    session_id  uuid             NOT NULL UNIQUE REFERENCES typing.sessions (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, activity, complete_on, amount, punctuation, numbers, uppercase)
);

-- +goose Down
DROP TABLE IF EXISTS typing.personal_bests;
DROP TABLE IF EXISTS typing.session_raw;
DROP TABLE IF EXISTS typing.sessions;
DROP SCHEMA IF EXISTS typing;
