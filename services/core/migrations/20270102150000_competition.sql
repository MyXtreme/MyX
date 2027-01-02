-- +goose Up
CREATE SCHEMA IF NOT EXISTS competition;

-- Live races that are over. One among guests only is not stored.
CREATE TABLE competition.races (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    started_at  TIMESTAMPTZ NOT NULL,
    complete_on TEXT        NOT NULL CHECK (complete_on IN ('timeEnd', 'textEnd')),
    amount      INTEGER     NOT NULL, -- seconds or words, as complete_on says
    punctuation BOOLEAN     NOT NULL,
    numbers     BOOLEAN     NOT NULL,
    uppercase   BOOLEAN     NOT NULL,
    players     INTEGER     NOT NULL  -- with the guests, who have no row below
);

-- How each signed-in player did.
CREATE TABLE competition.race_participants (
    race_id  uuid             NOT NULL REFERENCES competition.races (id) ON DELETE CASCADE,
    user_id  uuid             NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    place    INTEGER,                   -- from 1; null for one who didn't finish
    wpm      DOUBLE PRECISION NOT NULL,
    accuracy DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (race_id, user_id)
);

CREATE INDEX race_participants_user_id_idx ON competition.race_participants (user_id);

-- +goose Down
DROP TABLE IF EXISTS competition.race_participants;
DROP TABLE IF EXISTS competition.races;
DROP SCHEMA IF EXISTS competition;
