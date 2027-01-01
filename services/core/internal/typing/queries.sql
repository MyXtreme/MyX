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

-- name: CreateTicket :one
INSERT INTO typing.run_tickets (
    user_id, complete_on, amount, punctuation, numbers, uppercase, text, expires_at
) VALUES (
    @user_id, @complete_on, @amount, @punctuation, @numbers, @uppercase, @text,
    now() + @valid_seconds::integer * interval '1 second'
)
RETURNING id;

-- name: RedeemTicket :one
-- Deletes the ticket as it reads it, so it counts once even when two uploads
-- race. Ages are by the database's clock, which also issued it.
DELETE FROM typing.run_tickets
WHERE id = @id AND user_id = @user_id
RETURNING complete_on, amount, punctuation, numbers, uppercase, text,
    (expires_at <= now())::boolean AS expired,
    (extract(epoch FROM now() - issued_at) * 1000)::bigint AS age_ms;

-- name: DeleteExpiredTickets :execrows
DELETE FROM typing.run_tickets WHERE expires_at <= now();

-- name: LockDailyProgress :exec
-- One recount of a user's day at a time, or an older count could land last.
SELECT pg_advisory_xact_lock(hashtextextended('daily_progress:' || @user_id::uuid::text || ':' || @day::date::text, 0));

-- name: RecountDailyProgress :exec
-- Counts the whole day again, so running it twice changes nothing.
INSERT INTO typing.daily_progress (user_id, day, runs, typed_ms, wpm, best_wpm, accuracy)
SELECT @user_id::uuid, @day::date, count(*),
    sum((metrics -> 'details' ->> 'durationMs')::bigint),
    avg((metrics -> 'summary' ->> 'wpm')::double precision),
    max((metrics -> 'summary' ->> 'wpm')::double precision),
    avg((metrics -> 'summary' ->> 'accuracy')::double precision)
FROM typing.sessions s
WHERE s.user_id = @user_id::uuid AND s.verdict = 'accepted'
    AND s.finished_at >= @day::date::timestamp AT TIME ZONE 'UTC'
    AND s.finished_at < (@day::date + 1)::timestamp AT TIME ZONE 'UTC'
HAVING count(*) > 0
ON CONFLICT (user_id, day) DO UPDATE
SET runs = excluded.runs, typed_ms = excluded.typed_ms, wpm = excluded.wpm,
    best_wpm = excluded.best_wpm, accuracy = excluded.accuracy;
