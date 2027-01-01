// Package ratelimit limits how often a key (an IP, an account) may do
// something. The counts are kept in Redis, so every instance of the API shares
// them and a restart doesn't clear them. While Redis is away each process
// counts for itself: a little too generous, but never open and never shut.
package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisTimeout bounds what a slow Redis adds to a request.
const redisTimeout = 300 * time.Millisecond

// Limits makes limiters that count in the same place.
type Limits struct {
	redis   *redis.Client // nil counts in this process only
	prefix  string
	timeout time.Duration
}

// New returns limits kept in Redis, under keys that start with prefix.
func New(client *redis.Client, prefix string) *Limits {
	return &Limits{redis: client, prefix: prefix + "ratelimit:", timeout: redisTimeout}
}

// InProcess returns limits that need no Redis, for tests.
func InProcess() *Limits { return &Limits{} }

// Bucket allows a burst per key, then one call per interval.
type Bucket struct {
	shared shared
	local  *localBucket
}

// Bucket allows burst calls at once, refilling one per every. The name keeps
// its counts apart from those of other limiters.
func (l *Limits) Bucket(name string, burst int, every time.Duration) *Bucket {
	return &Bucket{
		shared: shared{l.redis, l.timeout, bucketScript, l.prefix + name + ":", []any{
			every.Milliseconds(), (time.Duration(burst) * every).Milliseconds(),
		}},
		local: newLocalBucket(burst, every),
	}
}

// Allow takes one call from key's bucket. When it is empty, it returns false
// and how long to wait.
func (b *Bucket) Allow(ctx context.Context, key string) (retryAfter time.Duration, ok bool) {
	if wait, ok := b.shared.take(ctx, key); ok {
		return wait, wait == 0
	}
	return b.local.allow(key)
}

// Backoff blocks a key for longer and longer as its failures add up.
type Backoff struct {
	shared shared
	local  *localBackoff
}

// Backoff lets free attempts through, then blocks for base, doubling after
// every further attempt up to max. A key quiet for forget starts over; forget
// must be longer than max.
func (l *Limits) Backoff(name string, free int, base, max, forget time.Duration) *Backoff {
	return &Backoff{
		shared: shared{l.redis, l.timeout, backoffScript, l.prefix + name + ":", []any{
			free, base.Milliseconds(), max.Milliseconds(), forget.Milliseconds(),
		}},
		local: newLocalBackoff(free, base, max, forget),
	}
}

// Attempt counts an attempt as failed until Reset says otherwise. Counting up
// front means parallel attempts cannot all slip in before the first failure.
// Blocked attempts are not counted, so hammering does not extend the block.
func (b *Backoff) Attempt(ctx context.Context, key string) (retryAfter time.Duration, ok bool) {
	if wait, ok := b.shared.take(ctx, key); ok {
		return wait, wait == 0
	}
	return b.local.attempt(key)
}

// Reset forgets key's failures (it proved itself).
func (b *Backoff) Reset(ctx context.Context, key string) {
	b.shared.forget(ctx, key)
	b.local.reset(key)
}

// shared is a limiter in Redis. Its script reads and writes in one step, so
// parallel calls can't all see the count from before the others.
type shared struct {
	redis   *redis.Client
	timeout time.Duration
	script  *redis.Script
	prefix  string
	args    []any
}

// take runs the script, which answers with the time to wait in ms: 0 lets the
// call through. ok is false when Redis did not answer.
func (s shared) take(ctx context.Context, key string) (wait time.Duration, ok bool) {
	if s.redis == nil {
		return 0, false
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	ms, err := s.script.Run(ctx, s.redis, []string{s.keyOf(key)}, s.args...).Int64()
	if err != nil {
		slog.WarnContext(ctx, "rate limit counted in process", "err", err)
		return 0, false
	}
	return time.Duration(ms) * time.Millisecond, true
}

func (s shared) forget(ctx context.Context, key string) {
	if s.redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	if err := s.redis.Del(ctx, s.keyOf(key)).Err(); err != nil {
		slog.WarnContext(ctx, "rate limit not reset", "err", err)
	}
}

// keyOf hashes the key: Redis needs no list of our users' emails and
// addresses.
func (s shared) keyOf(key string) string {
	sum := sha256.Sum256([]byte(key))
	return s.prefix + hex.EncodeToString(sum[:16])
}

// Both scripts use the clock of Redis, the one clock every instance shares.

// bucketScript is localBucket.allow: the key holds when the bucket is full
// again, and expires then.
var bucketScript = redis.NewScript(`
local every, burst = tonumber(ARGV[1]), tonumber(ARGV[2])
local time = redis.call('TIME')
local now = time[1] * 1000 + math.floor(time[2] / 1000)
local fullAt = math.max(tonumber(redis.call('GET', KEYS[1]) or 0), now) + every
local wait = fullAt - now - burst
if wait > 0 then return wait end
redis.call('SET', KEYS[1], string.format('%.0f', fullAt), 'PX', fullAt - now)
return 0
`)

// backoffScript is localBackoff.attempt: the key expires once it has been
// quiet long enough to be forgotten.
var backoffScript = redis.NewScript(`
local free, base, max, forget = tonumber(ARGV[1]), tonumber(ARGV[2]), tonumber(ARGV[3]), tonumber(ARGV[4])
local time = redis.call('TIME')
local now = time[1] * 1000 + math.floor(time[2] / 1000)
local wait = tonumber(redis.call('HGET', KEYS[1], 'blockedUntil') or 0) - now
if wait > 0 then return wait end
local over = redis.call('HINCRBY', KEYS[1], 'failures', 1) - free
if over >= 0 then
  local block = math.min(base * 2 ^ over, max)
  redis.call('HSET', KEYS[1], 'blockedUntil', string.format('%.0f', now + block))
end
redis.call('PEXPIRE', KEYS[1], forget)
return 0
`)
