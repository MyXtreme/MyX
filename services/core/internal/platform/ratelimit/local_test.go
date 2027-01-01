package ratelimit

import (
	"testing"
	"testing/synctest"
	"time"
)

// synctest gives each test a fake clock: time.Sleep returns at once and
// time.Now moves by exactly that much.

func TestLocalBucketBurstThenRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newLocalBucket(3, time.Second)
		for i := range 3 {
			if _, ok := b.allow("a"); !ok {
				t.Fatalf("call %d refused inside the burst", i+1)
			}
		}
		if wait, ok := b.allow("a"); ok || wait != time.Second {
			t.Fatalf("4th call: wait %v, ok %v; want 1s, false", wait, ok)
		}
		if _, ok := b.allow("b"); !ok {
			t.Error("keys must not share a bucket")
		}
		time.Sleep(time.Second)
		if _, ok := b.allow("a"); !ok {
			t.Error("refused after a refill")
		}
		if _, ok := b.allow("a"); ok {
			t.Error("one interval must refill one call only")
		}
	})
}

func TestLocalBackoffGrowsAndIsCapped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newLocalBackoff(2, time.Second, 4*time.Second, time.Minute)
		b.attempt("a")
		b.attempt("a")
		for _, want := range []time.Duration{1, 2, 4, 4} {
			want *= time.Second
			if wait, ok := b.attempt("a"); ok || wait != want {
				t.Fatalf("wait %v, ok %v; want %v, false", wait, ok, want)
			}
			time.Sleep(want)
			if _, ok := b.attempt("a"); !ok {
				t.Fatalf("still blocked after %v", want)
			}
		}
	})
}

func TestLocalBackoffResetAndForget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newLocalBackoff(1, time.Second, time.Second, time.Minute)
		b.attempt("a")
		b.reset("a")
		if _, ok := b.attempt("a"); !ok {
			t.Error("blocked after Reset")
		}
		time.Sleep(2 * time.Minute)
		b.attempt("other") // sweeps
		if len(b.entries) != 1 {
			t.Errorf("%d entries kept, want only the new one", len(b.entries))
		}
	})
}
