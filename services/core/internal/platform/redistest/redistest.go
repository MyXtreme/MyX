// Package redistest gives integration tests a real Redis.
package redistest

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
)

// New connects to the Redis that TEST_REDIS_URL names. The test must start
// all of its keys with the prefix; they are deleted after it. Without
// TEST_REDIS_URL the test is skipped.
func New(t *testing.T) (client *redis.Client, prefix string) {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	client = redis.NewClient(opts)
	prefix = "myx-test-" + strings.ToLower(rand.Text()) + ":"
	t.Cleanup(func() {
		Wipe(context.Background(), t, client, prefix)
		_ = client.Close()
	})
	if err := client.Ping(t.Context()).Err(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	return client, prefix
}

// Wipe deletes every key that starts with the prefix.
func Wipe(ctx context.Context, t *testing.T, client *redis.Client, prefix string) {
	t.Helper()
	keys := client.Scan(ctx, 0, prefix+"*", 1000).Iterator()
	for key := range keys.Vals(ctx) {
		if err := client.Del(ctx, key).Err(); err != nil {
			t.Error(err)
		}
	}
	if err := keys.Err(); err != nil {
		t.Error(err)
	}
}
