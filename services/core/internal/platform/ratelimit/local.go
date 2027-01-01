package ratelimit

import (
	"sync"
	"time"
)

// sweepEvery is how often stale keys are dropped, so the maps stay bounded.
const sweepEvery = time.Minute

// localBucket is a token bucket stored as one time per key: the moment the
// bucket is full again. Each call pushes that moment one interval further.
type localBucket struct {
	burst time.Duration
	every time.Duration

	mu        sync.Mutex
	fullAt    map[string]time.Time
	nextSweep time.Time
}

func newLocalBucket(burst int, every time.Duration) *localBucket {
	return &localBucket{
		burst:  time.Duration(burst) * every,
		every:  every,
		fullAt: map[string]time.Time{},
	}
}

func (b *localBucket) allow(key string) (retryAfter time.Duration, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if now.After(b.nextSweep) {
		for k, fullAt := range b.fullAt {
			if !fullAt.After(now) {
				delete(b.fullAt, k)
			}
		}
		b.nextSweep = now.Add(sweepEvery)
	}

	fullAt := b.fullAt[key]
	if fullAt.Before(now) {
		fullAt = now
	}
	fullAt = fullAt.Add(b.every)
	if wait := fullAt.Sub(now) - b.burst; wait > 0 {
		return wait, false
	}
	b.fullAt[key] = fullAt
	return 0, true
}

// localBackoff counts the failures of each key.
type localBackoff struct {
	free      int
	base, max time.Duration
	forget    time.Duration

	mu        sync.Mutex
	entries   map[string]backoffEntry
	nextSweep time.Time
}

type backoffEntry struct {
	failures     int
	last         time.Time
	blockedUntil time.Time
}

func newLocalBackoff(free int, base, max, forget time.Duration) *localBackoff {
	return &localBackoff{free: free, base: base, max: max, forget: forget, entries: map[string]backoffEntry{}}
}

func (b *localBackoff) attempt(key string) (retryAfter time.Duration, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if now.After(b.nextSweep) {
		for k, e := range b.entries {
			if now.Sub(e.last) > b.forget {
				delete(b.entries, k)
			}
		}
		b.nextSweep = now.Add(sweepEvery)
	}

	e := b.entries[key]
	if now.Sub(e.last) > b.forget {
		e = backoffEntry{}
	}
	if wait := e.blockedUntil.Sub(now); wait > 0 {
		return wait, false
	}
	e.failures++
	e.last = now
	if over := e.failures - b.free; over >= 0 {
		block := b.base
		for range over {
			if block >= b.max {
				break
			}
			block *= 2
		}
		e.blockedUntil = now.Add(min(block, b.max))
	}
	b.entries[key] = e
	return 0, true
}

func (b *localBackoff) reset(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.entries, key)
}
