-- name: InsertRace :one
INSERT INTO competition.races (
    started_at, complete_on, amount, punctuation, numbers, uppercase, passage_id, players
) VALUES (
    @started_at, @complete_on, @amount, @punctuation, @numbers, @uppercase, @passage_id, @players
)
RETURNING id;

-- name: InsertParticipant :exec
INSERT INTO competition.race_participants (race_id, user_id, ticket_id, place, wpm, accuracy)
VALUES (@race_id, @user_id, @ticket_id, @place, @wpm, @accuracy);

-- name: ListPlacings :many
-- Without the players who didn't finish: they have no place.
SELECT p.ticket_id, p.place::integer AS place, r.players
FROM competition.race_participants p
JOIN competition.races r ON r.id = p.race_id
WHERE p.ticket_id = ANY(@ticket_ids::uuid[]) AND p.place IS NOT NULL;
