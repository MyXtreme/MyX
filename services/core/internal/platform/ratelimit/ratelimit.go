// Package ratelimit holds in-process limiters keyed by a string (an IP, an
// account). They count per process; they move to Redis once there are several
// instances (docs/BACKEND.md §5.5).
package ratelimit

import (
	"sync"
	"time"
)

// sweepEvery is how often stale keys are dropped, so the maps stay bounded.
const sweepEvery = time.Minute

// Bucket allows a burst per key, then one call per interval.
//
// It is a token bucket stored as one time per key: the moment the bucket is
// full again. Each call pushes that moment one interval further.
type Bucket struct {
	burst time.Duration
	every time.Duration

	mu        sync.Mutex
	fullAt    map[string]time.Time
	nextSweep time.Time
}

// NewBucket allows burst calls at once, refilling one per every.
func NewBucket(burst int, every time.Duration) *Bucket {
	return &Bucket{
		burst:  time.Duration(burst) * every,
		every:  every,
		fullAt: map[string]time.Time{},
	}
}

// Allow takes one call from key's bucket. When it is empty, it returns false
// and how long to wait.
func (b *Bucket) Allow(key string) (retryAfter time.Duration, ok bool) {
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

// Backoff blocks a key for longer and longer as its failures add up.
type Backoff struct {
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

// NewBackoff lets free attempts through, then blocks for base, doubling after
// every further attempt up to max. A key quiet for forget starts over; forget
// must be longer than max.
func NewBackoff(free int, base, max, forget time.Duration) *Backoff {
	return &Backoff{free: free, base: base, max: max, forget: forget, entries: map[string]backoffEntry{}}
}

// Attempt counts an attempt as failed until Reset says otherwise. Counting up
// front means parallel attempts cannot all slip in before the first failure.
// Blocked attempts are not counted, so hammering does not extend the block.
func (b *Backoff) Attempt(key string) (retryAfter time.Duration, ok bool) {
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

// Reset forgets key's failures (it proved itself).
func (b *Backoff) Reset(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.entries, key)
}
