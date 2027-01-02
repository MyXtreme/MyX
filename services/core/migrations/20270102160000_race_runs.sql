-- +goose Up
-- What a run was typed on, and with which ticket. A live race keeps the ids of
-- the tickets it gave its players: that is how a race and a run find each other.
ALTER TABLE typing.sessions
    ADD COLUMN passage_id TEXT, -- a quote or story (passages.json); null for random words
    ADD COLUMN ticket_id  uuid; -- null without one

-- To find somebody to race: the runs on one quote or story.
CREATE INDEX sessions_passage_id_idx ON typing.sessions (passage_id)
    WHERE passage_id IS NOT NULL AND verdict = 'accepted';

-- What users decided about their runs. Without a row the defaults hold.
CREATE TABLE typing.settings (
    user_id    uuid    PRIMARY KEY REFERENCES identity.users (id) ON DELETE CASCADE,
    recordings BOOLEAN NOT NULL -- whether others may race the user's earlier runs
);

ALTER TABLE competition.races ADD COLUMN passage_id TEXT;
ALTER TABLE competition.race_participants ADD COLUMN ticket_id uuid;

CREATE INDEX race_participants_ticket_id_idx ON competition.race_participants (ticket_id);

-- +goose Down
DROP INDEX IF EXISTS competition.race_participants_ticket_id_idx;
ALTER TABLE competition.race_participants DROP COLUMN IF EXISTS ticket_id;
ALTER TABLE competition.races DROP COLUMN IF EXISTS passage_id;
DROP TABLE IF EXISTS typing.settings;
DROP INDEX IF EXISTS typing.sessions_passage_id_idx;
ALTER TABLE typing.sessions
    DROP COLUMN IF EXISTS passage_id,
    DROP COLUMN IF EXISTS ticket_id;
