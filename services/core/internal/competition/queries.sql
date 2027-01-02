-- name: InsertRace :one
INSERT INTO competition.races (started_at, complete_on, amount, punctuation, numbers, uppercase, players)
VALUES (@started_at, @complete_on, @amount, @punctuation, @numbers, @uppercase, @players)
RETURNING id;

-- name: InsertParticipant :exec
INSERT INTO competition.race_participants (race_id, user_id, place, wpm, accuracy)
VALUES (@race_id, @user_id, @place, @wpm, @accuracy);
