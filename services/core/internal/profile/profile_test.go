package profile

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/dbtest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
)

const path = "/v1/me/preferences"

// fixture is the profile module behind real accounts.
type fixture struct {
	t    *testing.T
	pool *pgxpool.Pool
	url  string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Parallel()
	pool := dbtest.New(t)
	accounts := identity.NewService(pool, jobstest.Queue(t, pool), mail.LogSender{}, "https://app.example")
	guard := identity.NewHandler(accounts, ratelimit.InProcess(), false, false)
	mux := http.NewServeMux()
	guard.Routes(mux)
	NewHandler(NewService(pool), guard.RequireUser).Routes(mux)
	server := httptest.NewServer(httpx.Guard(mux))
	t.Cleanup(server.Close)
	return &fixture{t: t, pool: pool, url: server.URL}
}

// browser is a client with its own cookies.
type browser struct {
	f      *fixture
	client *http.Client
}

func (f *fixture) browser() *browser {
	jar, err := cookiejar.New(nil)
	if err != nil {
		f.t.Fatal(err)
	}
	return &browser{f, &http.Client{Jar: jar}}
}

// signedUp is a browser signed in to a new account.
func (f *fixture) signedUp(name string) *browser {
	f.t.Helper()
	b := f.browser()
	b.expect(201, "", "POST", "/v1/auth/sign-up",
		fmt.Sprintf(`{"email": "%s@myx.example", "username": "%s", "password": "correct horse battery"}`, name, name))
	return b
}

// expect sends the request, checks the status and the error code, and
// returns the raw body.
func (b *browser) expect(status int, code, method, path, body string) string {
	b.f.t.Helper()
	req, err := http.NewRequest(method, b.f.url+path, strings.NewReader(body))
	if err != nil {
		b.f.t.Fatal(err)
	}
	req.Header.Set(httpx.CSRFHeader, "1")
	res, err := b.client.Do(req)
	if err != nil {
		b.f.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		b.f.t.Fatal(err)
	}
	var failure httpx.Error
	if len(data) > 0 {
		if err := json.Unmarshal(data, &failure); err != nil {
			b.f.t.Fatalf("%s %s: %v in %q", method, path, err, data)
		}
	}
	if res.StatusCode != status || failure.Code != code {
		b.f.t.Fatalf("%s %s %s = %d %q, want %d %q", method, path, body, res.StatusCode, failure.Code, status, code)
	}
	return string(data)
}

func document(key, value string, updatedAt time.Time) string {
	return fmt.Sprintf(`{"key": %q, "value": %s, "updatedAt": %q}`, key, value, updatedAt.Format(time.RFC3339Nano))
}

func (b *browser) put(key, value string, updatedAt time.Time) {
	b.f.t.Helper()
	b.expect(204, "", "PUT", path, document(key, value, updatedAt))
}

type entry struct {
	Value     map[string]any
	UpdatedAt time.Time
}

func (b *browser) entries() map[string]entry {
	b.f.t.Helper()
	var body struct{ Entries map[string]entry }
	if err := json.Unmarshal([]byte(b.expect(200, "", "GET", path, "")), &body); err != nil {
		b.f.t.Fatal(err)
	}
	return body.Entries
}

func (b *browser) wantTheme(want string) {
	b.f.t.Helper()
	if got := b.entries()["shell.preferences"].Value["theme"]; got != want {
		b.f.t.Errorf("theme = %v, want %s", got, want)
	}
}

func theme(name string) string { return fmt.Sprintf(`{"theme": %q}`, name) }

func TestSignedOut(t *testing.T) {
	b := newFixture(t).browser()
	b.expect(401, "unauthenticated", "GET", path, "")
	b.expect(401, "unauthenticated", "PUT", path, document("shell.preferences", theme("dark"), time.Now()))
}

func TestNewAccountHasNoEntries(t *testing.T) {
	b := newFixture(t).signedUp("iks")
	// An object, not null: clients read keys from it.
	if got := strings.TrimSpace(b.expect(200, "", "GET", path, "")); got != `{"entries":{}}` {
		t.Errorf("body = %s", got)
	}
}

func TestSavedDocumentsReachAnotherBrowser(t *testing.T) {
	f := newFixture(t)
	a := f.signedUp("iks")
	changed := time.Now().Add(-time.Hour).Truncate(time.Millisecond)
	a.put("shell.preferences", theme("dark"), changed)
	a.put("myxtype.typingPrefs", `{"config": {"duration": 60, "difficulty": {"numbers": true}}}`, changed.Add(time.Minute))

	b := f.browser()
	b.expect(200, "", "POST", "/v1/auth/sign-in", `{"email": "iks@myx.example", "password": "correct horse battery"}`)
	b.wantTheme("dark")
	entries := b.entries()
	if len(entries) != 2 {
		t.Fatalf("entries = %v", entries)
	}
	if got := entries["shell.preferences"].UpdatedAt; !got.Equal(changed) || got.Location() != time.UTC {
		t.Errorf("updatedAt = %v, want %v in UTC", got, changed)
	}
	if got := fmt.Sprint(entries["myxtype.typingPrefs"].Value); got != "map[config:map[difficulty:map[numbers:true] duration:60]]" {
		t.Errorf("typing preferences = %s", got)
	}
}

func TestNewestChangeStays(t *testing.T) {
	b := newFixture(t).signedUp("iks")
	changed := time.Now().Add(-time.Hour)
	b.put("shell.preferences", theme("dark"), changed)
	b.put("shell.preferences", theme("iron-gall"), changed.Add(-time.Second)) // late, and not an error
	b.wantTheme("dark")
	b.put("shell.preferences", theme("type-writer"), changed.Add(time.Second))
	b.wantTheme("type-writer")
}

func TestNewestChangeStaysWhenWritesRace(t *testing.T) {
	b := newFixture(t).signedUp("iks")
	changed := time.Now().Add(-time.Hour)
	var wg sync.WaitGroup
	for i := range 20 {
		body := document("shell.preferences", theme(fmt.Sprint(i)), changed.Add(time.Duration(i)*time.Second))
		wg.Go(func() {
			req, err := http.NewRequest("PUT", b.f.url+path, strings.NewReader(body))
			if err != nil {
				t.Error(err)
				return
			}
			req.Header.Set(httpx.CSRFHeader, "1")
			res, err := b.client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			_ = res.Body.Close()
			if res.StatusCode != http.StatusNoContent {
				t.Errorf("status = %d", res.StatusCode)
			}
		})
	}
	wg.Wait()
	b.wantTheme("19")
}

func TestFutureChangeCountsAsNow(t *testing.T) {
	b := newFixture(t).signedUp("iks")
	b.put("shell.preferences", theme("dark"), time.Now().Add(24*time.Hour))
	// A minute of slack: the database has its own clock.
	if got := b.entries()["shell.preferences"].UpdatedAt; time.Until(got).Abs() > time.Minute {
		t.Errorf("updatedAt = %v, want about now", got)
	}
}

func TestAccountsAreSeparate(t *testing.T) {
	f := newFixture(t)
	iks, ada := f.signedUp("iks"), f.signedUp("ada")
	iks.put("shell.preferences", theme("dark"), time.Now().Add(-time.Hour))
	if got := ada.entries(); len(got) != 0 {
		t.Errorf("ada sees %v", got)
	}
	ada.put("shell.preferences", theme("iron-gall"), time.Now().Add(-time.Minute))
	iks.wantTheme("dark")
	ada.wantTheme("iron-gall")
}

func TestPutRejects(t *testing.T) {
	b := newFixture(t).signedUp("iks")
	now := time.Now()
	tests := []struct {
		name, body, code string
		status           int
	}{
		{"unknown key", document("shell.secrets", `{}`, now), "invalid-preference", 422},
		{"no key", `{"value": {}, "updatedAt": "2026-12-27T10:00:00Z"}`, "invalid-preference", 422},
		{"null", document("shell.preferences", `null`, now), "invalid-preference", 422},
		{"array", document("shell.preferences", `[]`, now), "invalid-preference", 422},
		{"string", document("shell.preferences", `"{}"`, now), "invalid-preference", 422},
		{"no value", `{"key": "shell.preferences", "updatedAt": "2026-12-27T10:00:00Z"}`, "invalid-preference", 422},
		{"no time", `{"key": "shell.preferences", "value": {}}`, "invalid-preference", 422},
		{"text jsonb refuses", document("shell.preferences", `{"theme": "\u0000"}`, now), "invalid-preference", 422},
		{"number jsonb refuses", document("shell.preferences", `{"size": 1e999999}`, now), "invalid-preference", 422},
		{"not a time", `{"key": "shell.preferences", "value": {}, "updatedAt": "soon"}`, "invalid-request", 400},
		{"unknown field", `{"key": "shell.preferences", "value": {}, "user": "ada"}`, "invalid-request", 400},
		{"too large", document("shell.preferences", `{"a": "`+strings.Repeat("a", 16<<10)+`"}`, now), "body-too-large", 413},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			(&browser{&fixture{t: t, url: b.f.url}, b.client}).expect(tt.status, tt.code, "PUT", path, tt.body)
		})
	}
	if got := b.entries(); len(got) != 0 {
		t.Errorf("stored %v", got)
	}
}

func TestDeletingAnAccountDeletesItsPreferences(t *testing.T) {
	f := newFixture(t)
	f.signedUp("iks").put("shell.preferences", theme("dark"), time.Now())
	if _, err := f.pool.Exec(t.Context(), "DELETE FROM identity.users"); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM profile.preferences").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d documents left", left)
	}
}
