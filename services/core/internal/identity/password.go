package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argonParams are stored inside every hash, so they can be raised later
// without breaking the passwords hashed before.
type argonParams struct {
	memoryKiB uint32
	time      uint32
	threads   uint8
}

// OWASP's recommended argon2id setting: 19 MiB, 2 passes, 1 thread.
var defaultParams = argonParams{memoryKiB: 19 * 1024, time: 2, threads: 1}

const (
	saltBytes = 16
	keyBytes  = 32
)

// hasher runs argon2id with a cap on how many run at once: each one takes
// 19 MiB and a core, so unbounded sign-ins could exhaust the server.
type hasher struct {
	slots chan struct{}
	// dummy is verified when an account does not exist, so that answer takes
	// as long as a wrong password.
	dummy string
}

func newHasher() *hasher {
	return &hasher{
		slots: make(chan struct{}, runtime.GOMAXPROCS(0)),
		dummy: encodeHash(rand.Text(), defaultParams),
	}
}

func (h *hasher) acquire(ctx context.Context) (release func(), err error) {
	select {
	case h.slots <- struct{}{}:
		return func() { <-h.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// hash returns the password's hash in the standard PHC string format.
func (h *hasher) hash(ctx context.Context, password string) (string, error) {
	release, err := h.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return encodeHash(password, defaultParams), nil
}

// verify reports whether password matches encoded.
func (h *hasher) verify(ctx context.Context, password, encoded string) (bool, error) {
	p, salt, key, err := decodeHash(encoded)
	if err != nil {
		return false, err
	}
	release, err := h.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	got := argon2.IDKey([]byte(password), salt, p.time, p.memoryKiB, p.threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

var b64 = base64.RawStdEncoding

func encodeHash(password string, p argonParams) string {
	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt) // never fails: crypto/rand aborts the program instead
	key := argon2.IDKey([]byte(password), salt, p.time, p.memoryKiB, p.threads, keyBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memoryKiB, p.time, p.threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

func decodeHash(encoded string) (p argonParams, salt, key []byte, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return p, nil, nil, errors.New("unknown password hash format")
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memoryKiB, &p.time, &p.threads); err != nil {
		return p, nil, nil, fmt.Errorf("password hash parameters: %w", err)
	}
	if salt, err = b64.DecodeString(parts[4]); err != nil {
		return p, nil, nil, fmt.Errorf("password hash salt: %w", err)
	}
	if key, err = b64.DecodeString(parts[5]); err != nil {
		return p, nil, nil, fmt.Errorf("password hash key: %w", err)
	}
	if len(key) == 0 || p.time == 0 || p.threads == 0 {
		return p, nil, nil, errors.New("password hash is incomplete")
	}
	return p, salt, key, nil
}

// needsUpgrade reports whether encoded was made with other settings than
// today's. A hash it cannot read is left alone; verify already rejects those.
func needsUpgrade(encoded string) bool {
	p, _, _, err := decodeHash(encoded)
	return err == nil && p != defaultParams
}
