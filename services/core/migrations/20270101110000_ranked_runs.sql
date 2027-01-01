-- +goose Up
-- The passage of a ranked run, made here. Redeeming a ticket deletes it.
CREATE TABLE typing.run_tickets (
    id          uuid        PRIMARY KEY DEFAULT uuidv4(), -- random: an id says nothing about others
    user_id     uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    complete_on TEXT        NOT NULL,
    amount      INTEGER     NOT NULL,
    punctuation BOOLEAN     NOT NULL,
    numbers     BOOLEAN     NOT NULL,
    uppercase   BOOLEAN     NOT NULL,
    text        TEXT        NOT NULL,
    issued_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX run_tickets_user_id_idx ON typing.run_tickets (user_id);
CREATE INDEX run_tickets_expires_at_idx ON typing.run_tickets (expires_at);

-- What a user typed in a day (UTC), so a chart reads a row and not every run.
CREATE TABLE typing.daily_progress (
    user_id  uuid             NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    day      DATE             NOT NULL,
    runs     INTEGER          NOT NULL,
    typed_ms BIGINT           NOT NULL,
    wpm      DOUBLE PRECISION NOT NULL, -- the mean, as accuracy
    best_wpm DOUBLE PRECISION NOT NULL,
    accuracy DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (user_id, day)
);

CREATE SCHEMA IF NOT EXISTS leaderboard;

-- Each user's best ranked run on a board, per period. Redis holds the order;
-- this is what it is rebuilt from.
CREATE TABLE leaderboard.entries (
    board       TEXT             NOT NULL,
    period      TEXT             NOT NULL, -- 'day:2027-01-01', 'week:2026-12-28' or 'all'
    user_id     uuid             NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    wpm         DOUBLE PRECISION NOT NULL, -- in hundredths, as the board compares it
    accuracy    DOUBLE PRECISION NOT NULL,
    run_id      uuid             NOT NULL, -- typing.sessions, to check a result by hand
    achieved_at TIMESTAMPTZ      NOT NULL,
    ends_at     TIMESTAMPTZ,               -- of the period; null for 'all'
    PRIMARY KEY (board, period, user_id)
);

CREATE INDEX entries_user_id_idx ON leaderboard.entries (user_id);
CREATE INDEX entries_ends_at_idx ON leaderboard.entries (ends_at) WHERE ends_at IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS leaderboard.entries;
DROP SCHEMA IF EXISTS leaderboard;
DROP TABLE IF EXISTS typing.daily_progress;
DROP TABLE IF EXISTS typing.run_tickets;
