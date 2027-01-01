package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/MyXtreme/MyX/services/core/internal/platform/redistest"
)

// patient waits for Redis however busy the machine is: a call that gives up
// counts in the process, and these tests are about the shared count.
func patient(client *redis.Client, prefix string) *Limits {
	limits := New(client, prefix)
	limits.timeout = time.Minute
	return limits
}

func TestInstancesShareABucket(t *testing.T) {
	t.Parallel()
	client, prefix := redistest.New(t)
	instances := []*Bucket{
		patient(client, prefix).Bucket("uploads", 10, time.Hour),
		patient(client, prefix).Bucket("uploads", 10, time.Hour),
	}
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			if _, ok := instances[i%2].Allow(t.Context(), "iks"); ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if got := allowed.Load(); got != 10 {
		t.Errorf("%d calls got through, want 10", got)
	}
	wait, ok := instances[0].Allow(t.Context(), "iks")
	if ok || wait > time.Hour || wait < 59*time.Minute {
		t.Errorf("wait %v, ok %v; want about an hour, false", wait, ok)
	}
	if _, ok := instances[0].Allow(t.Context(), "ada"); !ok {
		t.Error("keys must not share a bucket")
	}
	if _, ok := patient(client, prefix).Bucket("tickets", 10, time.Hour).Allow(t.Context(), "iks"); !ok {
		t.Error("limiters must not share a bucket")
	}
}

func TestSharedBucketRefills(t *testing.T) {
	t.Parallel()
	client, prefix := redistest.New(t)
	b := patient(client, prefix).Bucket("b", 1, time.Second)
	b.Allow(t.Context(), "a")
	wait, ok := b.Allow(t.Context(), "a")
	if ok || wait <= 0 || wait > time.Second {
		t.Fatalf("wait %v, ok %v", wait, ok)
	}
	time.Sleep(wait + 20*time.Millisecond)
	if _, ok := b.Allow(t.Context(), "a"); !ok {
		t.Error("refused after a refill")
	}
}

func TestSharedBackoff(t *testing.T) {
	t.Parallel()
	client, prefix := redistest.New(t)
	b := patient(client, prefix).Backoff("b", 2, 500*time.Millisecond, time.Second, time.Minute)
	attempt := func() (time.Duration, bool) { return b.Attempt(t.Context(), "a") }
	attempt()
	failed := time.Now()
	attempt()
	for _, want := range []time.Duration{500, 1000, 1000} {
		want *= time.Millisecond
		wait, ok := attempt()
		// Redis counts in whole milliseconds, by its own clock.
		if least := want - time.Since(failed) - 5*time.Millisecond; ok || wait > want || wait < least {
			t.Fatalf("wait %v, ok %v; want %v to %v, false", wait, ok, least, want)
		}
		time.Sleep(wait + 10*time.Millisecond)
		failed = time.Now()
		if _, ok := attempt(); !ok {
			t.Fatalf("still blocked after %v", wait)
		}
	}
	b.Reset(t.Context(), "a")
	attempt()
	if _, ok := attempt(); !ok {
		t.Error("blocked after Reset")
	}
}

func TestLimitsHoldWithoutRedis(t *testing.T) {
	t.Parallel()
	gone := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialerRetries: 1})
	t.Cleanup(func() { _ = gone.Close() })
	limits := New(gone, "")
	bucket := limits.Bucket("b", 1, time.Hour)
	if _, ok := bucket.Allow(t.Context(), "a"); !ok {
		t.Error("the first call is refused")
	}
	if _, ok := bucket.Allow(t.Context(), "a"); ok {
		t.Error("the limit is gone")
	}
	backoff := limits.Backoff("c", 1, time.Hour, time.Hour, 2*time.Hour)
	backoff.Attempt(t.Context(), "a")
	if _, ok := backoff.Attempt(t.Context(), "a"); ok {
		t.Error("the backoff is gone")
	}
	backoff.Reset(t.Context(), "a")
	if _, ok := backoff.Attempt(t.Context(), "a"); !ok {
		t.Error("blocked after Reset")
	}
}
