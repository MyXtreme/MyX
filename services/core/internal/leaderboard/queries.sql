-- name: RaiseEntry :exec
-- The older run stays when the speeds are equal.
INSERT INTO leaderboard.entries AS entry (
    board, period, user_id, wpm, accuracy, run_id, achieved_at, ends_at
) VALUES (
    @board, @period, @user_id, @wpm, @accuracy, @run_id, @achieved_at, @ends_at
)
ON CONFLICT (board, period, user_id) DO UPDATE
SET wpm = excluded.wpm, accuracy = excluded.accuracy, run_id = excluded.run_id, achieved_at = excluded.achieved_at
WHERE excluded.wpm > entry.wpm;

-- name: ListScores :many
SELECT user_id, wpm, achieved_at FROM leaderboard.entries
WHERE board = @board AND period = @period;

-- name: GetEntries :many
SELECT user_id, wpm, accuracy FROM leaderboard.entries
WHERE board = @board AND period = @period AND user_id = ANY(@user_ids::uuid[]);

-- name: DeleteEndedEntries :execrows
DELETE FROM leaderboard.entries WHERE ends_at < now() - @keep_days::integer * interval '1 day';
