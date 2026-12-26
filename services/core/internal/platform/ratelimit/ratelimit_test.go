package ratelimit

import (
	"testing"
	"testing/synctest"
	"time"
)

// synctest gives each test a fake clock: time.Sleep returns at once and
// time.Now moves by exactly that much.

func TestBucketBurstThenRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBucket(3, time.Second)
		for i := range 3 {
			if _, ok := b.Allow("a"); !ok {
				t.Fatalf("call %d refused inside the burst", i+1)
			}
		}
		if wait, ok := b.Allow("a"); ok || wait != time.Second {
			t.Fatalf("4th call: wait %v, ok %v; want 1s, false", wait, ok)
		}
		if _, ok := b.Allow("b"); !ok {
			t.Error("keys must not share a bucket")
		}
		time.Sleep(time.Second)
		if _, ok := b.Allow("a"); !ok {
			t.Error("refused after a refill")
		}
		if _, ok := b.Allow("a"); ok {
			t.Error("one interval must refill one call only")
		}
	})
}

func TestBackoffGrowsAndIsCapped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBackoff(2, time.Second, 4*time.Second, time.Minute)
		b.Attempt("a")
		b.Attempt("a")
		for _, want := range []time.Duration{1, 2, 4, 4} {
			want *= time.Second
			if wait, ok := b.Attempt("a"); ok || wait != want {
				t.Fatalf("wait %v, ok %v; want %v, false", wait, ok, want)
			}
			time.Sleep(want)
			if _, ok := b.Attempt("a"); !ok {
				t.Fatalf("still blocked after %v", want)
			}
		}
	})
}

func TestBackoffResetAndForget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBackoff(1, time.Second, time.Second, time.Minute)
		b.Attempt("a")
		b.Reset("a")
		if _, ok := b.Attempt("a"); !ok {
			t.Error("blocked after Reset")
		}
		time.Sleep(2 * time.Minute)
		b.Attempt("other") // sweeps
		if len(b.entries) != 1 {
			t.Errorf("%d entries kept, want only the new one", len(b.entries))
		}
	})
}
