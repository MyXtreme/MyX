package identity

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	t.Parallel()
	h := newHasher()
	hash, err := h.hash(t.Context(), "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("unexpected format: %s", hash)
	}
	for password, want := range map[string]bool{"correct horse": true, "correct horsf": false, "": false} {
		if got, err := h.verify(t.Context(), password, hash); err != nil || got != want {
			t.Errorf("verify(%q) = %v, %v; want %v", password, got, err, want)
		}
	}
	if again, _ := h.hash(t.Context(), "correct horse"); again == hash {
		t.Error("equal passwords must not share a hash")
	}
}

func TestNeedsUpgrade(t *testing.T) {
	t.Parallel()
	// One setting changed at a time: any difference counts.
	for name, tt := range map[string]struct {
		change func(*argonParams)
		want   bool
	}{
		"same":    {func(*argonParams) {}, false},
		"memory":  {func(p *argonParams) { p.memoryKiB /= 2 }, true},
		"time":    {func(p *argonParams) { p.time-- }, true},
		"threads": {func(p *argonParams) { p.threads++ }, true},
	} {
		p := defaultParams
		tt.change(&p)
		if got := needsUpgrade(encodeHash("x", p)); got != tt.want {
			t.Errorf("%s: needsUpgrade = %v, want %v", name, got, tt.want)
		}
	}
	if needsUpgrade("broken") {
		t.Error("a broken hash must be left alone")
	}
}

// The reference vector pins us to real argon2id, not only to ourselves.
// From the argon2 reference implementation's test suite (src/test.c).
func TestVerifyReferenceVector(t *testing.T) {
	t.Parallel()
	const hash = "$argon2id$v=19$m=65536,t=2,p=1$c29tZXNhbHQ$CTFhFdXPJO1aFaMaO6Mm5c8y7cJHAph8ArZWb2GRPPc"
	if ok, err := newHasher().verify(t.Context(), "password", hash); err != nil || !ok {
		t.Errorf("verify = %v, %v; want true", ok, err)
	}
}

func TestVerifyRejectsBrokenHashes(t *testing.T) {
	t.Parallel()
	h := newHasher()
	for _, hash := range []string{"", "plain", "$argon2i$v=19$m=8,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=19$m=8,t=1,p=1$c2FsdA$", "$argon2id$v=19$m=8,t=0,p=1$c2FsdA$a2V5"} {
		if ok, err := h.verify(t.Context(), "x", hash); ok || err == nil {
			t.Errorf("verify against %q = %v, %v; want an error", hash, ok, err)
		}
	}
}
