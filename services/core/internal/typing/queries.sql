-- name: InsertSession :execrows
-- Inserts nothing when the id is already stored, by this user or another.
INSERT INTO typing.sessions (
    id, user_id, finished_at, activity, complete_on, amount,
    punctuation, numbers, uppercase, verdict, flags, metrics
) VALUES (
    @id, @user_id, @finished_at, @activity, @complete_on, @amount,
    @punctuation, @numbers, @uppercase, @verdict, @flags, @metrics
)
ON CONFLICT (id) DO NOTHING;

-- name: InsertRecord :exec
INSERT INTO typing.session_raw (session_id, record) VALUES (@session_id, @record);

-- name: RaisePersonalBest :exec
-- The older run stays when the speeds are equal.
INSERT INTO typing.personal_bests AS best (
    user_id, activity, complete_on, amount, punctuation, numbers, uppercase, wpm, session_id
) VALUES (
    @user_id, @activity, @complete_on, @amount, @punctuation, @numbers, @uppercase, @wpm, @session_id
)
ON CONFLICT (user_id, activity, complete_on, amount, punctuation, numbers, uppercase) DO UPDATE
SET wpm = excluded.wpm, session_id = excluded.session_id
WHERE excluded.wpm > best.wpm;

-- name: GetSession :one
SELECT sqlc.embed(s), (best.session_id IS NOT NULL)::boolean AS personal_best
FROM typing.sessions s
LEFT JOIN typing.personal_bests best ON best.session_id = s.id
WHERE s.id = @id AND s.user_id = @user_id;

-- name: ListSessions :many
-- The runs that finished before the given one, newest first.
SELECT sqlc.embed(s), (best.session_id IS NOT NULL)::boolean AS personal_best
FROM typing.sessions s
LEFT JOIN typing.personal_bests best ON best.session_id = s.id
WHERE s.user_id = @user_id AND (s.finished_at, s.id) < (@before_time::timestamptz, @before_id::uuid)
ORDER BY s.finished_at DESC, s.id DESC
LIMIT @max_rows;

-- name: GetRecord :one
SELECT raw.record
FROM typing.session_raw raw
JOIN typing.sessions s ON s.id = raw.session_id
WHERE s.id = @id AND s.user_id = @user_id;
