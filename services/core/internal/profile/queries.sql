-- name: ListPreferences :many
SELECT key, value, updated_at FROM profile.preferences WHERE user_id = $1;

-- name: PutPreference :exec
-- The newest change stays, whatever order the writes arrive in: a stale one
-- updates nothing, which is not an error. A clock that runs ahead counts as
-- now, or its writes would win until that time comes.
INSERT INTO profile.preferences AS p (user_id, key, value, updated_at)
VALUES (@user_id, @key, @value, least(@updated_at::timestamptz, now()))
ON CONFLICT (user_id, key) DO UPDATE
SET value = excluded.value, updated_at = excluded.updated_at
WHERE excluded.updated_at >= p.updated_at;
