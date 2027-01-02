package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/platform/dbtest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
)

const (
	email    = "kim@myx.example"
	password = "correct horse battery"
)

// outbox keeps the emails a test would have received.
type outbox struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (o *outbox) Send(_ context.Context, msg mail.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.sent = append(o.sent, msg)
	return nil
}

type fixture struct {
	t       *testing.T
	pool    *pgxpool.Pool
	service *Service
	outbox  *outbox
	url     string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Parallel()
	pool := dbtest.New(t)
	box := &outbox{}
	service := NewService(pool, jobstest.Queue(t, pool), box, "https://app.example")
	jobstest.Run(t, pool, service)
	mux := http.NewServeMux()
	NewHandler(service, ratelimit.InProcess(), false, false).Routes(mux)
	server := httptest.NewServer(httpx.Guard(mux))
	t.Cleanup(server.Close)
	return &fixture{t: t, pool: pool, service: service, outbox: box, url: server.URL}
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

type response struct {
	status int
	header http.Header
	Code   string
	userResponse
}

func (b *browser) do(method, path string, body map[string]string) response {
	b.f.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		b.f.t.Fatal(err)
	}
	req, err := http.NewRequest(method, b.f.url+path, bytes.NewReader(data))
	if err != nil {
		b.f.t.Fatal(err)
	}
	req.Header.Set(httpx.CSRFHeader, "1")
	res, err := b.client.Do(req)
	if err != nil {
		b.f.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	out := response{status: res.StatusCode, header: res.Header}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil && err != io.EOF {
		b.f.t.Fatalf("%s %s: %v", method, path, err)
	}
	return out
}

// expect sends the request and checks the status and the error code.
func (b *browser) expect(status int, code, method, path string, body map[string]string) response {
	b.f.t.Helper()
	res := b.do(method, path, body)
	if res.status != status || res.Code != code {
		b.f.t.Fatalf("%s %s = %d %q, want %d %q", method, path, res.status, res.Code, status, code)
	}
	return res
}

func (b *browser) signUp() response {
	b.f.t.Helper()
	return b.expect(201, "", "POST", "/v1/auth/sign-up", map[string]string{"email": email, "username": "Kim", "password": password})
}

func credentials(password string) map[string]string {
	return map[string]string{"email": email, "password": password}
}

var linkPattern = regexp.MustCompile(`https://app\.example/#([a-z-]+)=(\w+)`)

// lastToken waits for the emails and returns the newest link's token.
func (f *fixture) lastToken(purpose string) string {
	f.t.Helper()
	jobstest.Wait(f.t, f.pool)
	f.outbox.mu.Lock()
	defer f.outbox.mu.Unlock()
	if len(f.outbox.sent) == 0 {
		f.t.Fatal("no email sent")
	}
	msg := f.outbox.sent[len(f.outbox.sent)-1]
	link := linkPattern.FindStringSubmatch(msg.Body)
	if msg.To != email || link == nil || link[1] != purpose {
		f.t.Fatalf("want a %s link, got %+v", purpose, msg)
	}
	return link[2]
}

func TestSignUpStaysSignedInUntilSignOut(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.expect(401, "unauthenticated", "GET", "/v1/me", nil)

	created := b.signUp()
	cookie := created.header.Get("Set-Cookie")
	for _, want := range []string{"HttpOnly", "SameSite=Lax", "Path=/", "Max-Age=2592000"} {
		if !strings.Contains(cookie, want) {
			t.Errorf("cookie %q lacks %s", cookie, want)
		}
	}
	me := b.expect(200, "", "GET", "/v1/me", nil)
	if me.Username != "Kim" || me.Name != "" || me.Email != email || me.EmailVerified || me.ID == "" || me.ID != created.ID {
		t.Errorf("unexpected user %+v", me.userResponse)
	}

	// The cookie must be dead on the server, not only gone from the browser.
	stolen := f.browser()
	req, _ := http.NewRequest("GET", f.url, nil)
	stolen.client.Jar.SetCookies(req.URL, b.client.Jar.Cookies(req.URL))
	stolen.expect(200, "", "GET", "/v1/me", nil)
	b.expect(204, "", "POST", "/v1/auth/sign-out", nil)
	b.expect(401, "unauthenticated", "GET", "/v1/me", nil)
	stolen.expect(401, "unauthenticated", "GET", "/v1/me", nil)
}

func TestSecureCookie(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	(&Handler{secureCookies: true}).setCookie(rec, "x", 1)
	if got := rec.Header().Get("Set-Cookie"); !strings.Contains(got, "Secure") {
		t.Errorf("cookie %q lacks Secure", got)
	}
}

func TestSignUpRejects(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	tests := []struct {
		email, username, password string
		status                    int
		code                      string
	}{
		{strings.ToUpper(email), "Other", password, 409, "email-taken"},
		{"a@b.example", "KIM", password, 409, "username-taken"},
		{"a@b.example", "Admin", password, 409, "username-taken"}, // reserved
		{"nobody", "Other", password, 422, "invalid-email"},
		{"Kim <a@b.example>", "Other", password, 422, "invalid-email"},
		{"a@b.example\r\nBcc: c@d.example", "Other", password, 422, "invalid-email"},
		{"a@b.example", "", password, 422, "invalid-username"},
		{"a@b.example", "ab", password, 422, "invalid-username"},
		{"a@b.example", strings.Repeat("x", 21), password, 422, "invalid-username"},
		{"a@b.example", "two words", password, 422, "invalid-username"},
		{"a@b.example", "Other\n", password, 422, "invalid-username"},
		{"a@b.example", "guest-1234", password, 422, "invalid-username"}, // what a guest is called
		{"a@b.example", "\u041aim", password, 422, "invalid-username"},   // looks like Kim
		{"a@b.example", "Other", "too short", 422, "invalid-password"},
	}
	for _, tt := range tests {
		f.browser().expect(tt.status, tt.code, "POST", "/v1/auth/sign-up",
			map[string]string{"email": tt.email, "username": tt.username, "password": tt.password})
	}
}

func TestDeletingTheAccount(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.expect(401, "unauthenticated", "POST", "/v1/me/delete", map[string]string{"password": password})
	b.signUp()
	other := f.browser()
	other.expect(200, "", "POST", "/v1/auth/sign-in", credentials(password))

	b.expect(403, "wrong-password", "POST", "/v1/me/delete", map[string]string{"password": "not my password"})
	b.expect(200, "", "GET", "/v1/me", nil)
	b.expect(204, "", "POST", "/v1/me/delete", map[string]string{"password": password})
	b.expect(401, "unauthenticated", "GET", "/v1/me", nil)
	other.expect(401, "unauthenticated", "GET", "/v1/me", nil)
	b.expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in", credentials(password))

	b.signUp() // the email and the username are free again
}

func TestDeletingIsNoWayToGuessThePassword(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.signUp()
	for range 5 {
		b.expect(403, "wrong-password", "POST", "/v1/me/delete", map[string]string{"password": "not my password"})
	}
	b.do("POST", "/v1/me/delete", map[string]string{"password": "not my password"})
	b.expect(429, "rate-limited", "POST", "/v1/me/delete", map[string]string{"password": password})
}

// Whoever adds a table with a user_id has to let it go with the user.
func TestNothingOutlivesTheAccount(t *testing.T) {
	f := newFixture(t)
	var left []string
	err := f.pool.QueryRow(t.Context(), `
		SELECT coalesce(array_agg(c.table_schema || '.' || c.table_name), '{}')
		FROM information_schema.columns c
		WHERE c.column_name = 'user_id' AND NOT EXISTS (
			SELECT 1 FROM pg_constraint k
			WHERE k.conrelid = format('%I.%I', c.table_schema, c.table_name)::regclass
				AND k.confrelid = 'identity.users'::regclass AND k.confdeltype = 'c')`).Scan(&left)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("tables that keep a deleted user's rows: %v", left)
	}
}

func TestChangingNames(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.expect(401, "unauthenticated", "PATCH", "/v1/me", map[string]string{"name": "X"})
	b.signUp()
	signUpAs := func(name string) {
		t.Helper()
		f.browser().expect(201, "", "POST", "/v1/auth/sign-up",
			map[string]string{"email": name + "@other.example", "username": name, "password": password})
	}
	signUpAs("Ada")

	check := func(got response, username, name string) {
		t.Helper()
		if got.Username != username || got.Name != name || got.Email != email {
			t.Errorf("user = %+v, want %q and %q", got.userResponse, username, name)
		}
	}
	for _, step := range []struct {
		change         map[string]string
		username, name string // after it
	}{
		{map[string]string{"name": " Kim X. "}, "Kim", "Kim X."},
		{map[string]string{"username": "kim"}, "kim", "Kim X."}, // their own, in another case
		{map[string]string{"username": "x_7", "name": ""}, "x_7", ""},
		{map[string]string{}, "x_7", ""},
	} {
		check(b.expect(200, "", "PATCH", "/v1/me", step.change), step.username, step.name)
		check(b.expect(200, "", "GET", "/v1/me", nil), step.username, step.name)
	}
	signUpAs("Kim") // free again

	for _, refused := range []struct {
		change map[string]string
		status int
		code   string
	}{
		{map[string]string{"username": "ADA", "name": "New"}, 409, "username-taken"},
		{map[string]string{"username": "MyX", "name": "New"}, 409, "username-taken"}, // reserved
		{map[string]string{"username": "a b", "name": "New"}, 422, "invalid-username"},
		{map[string]string{"username": "new", "name": "evil\u202ename"}, 422, "invalid-name"},
		{map[string]string{"username": "new", "name": strings.Repeat("x", 41)}, 422, "invalid-name"},
	} {
		b.expect(refused.status, refused.code, "PATCH", "/v1/me", refused.change)
	}
	check(b.expect(200, "", "GET", "/v1/me", nil), "x_7", "")

	// Who was given a reserved username can still change the rest.
	if _, err := f.pool.Exec(t.Context(), "UPDATE identity.users SET username = 'MyX' WHERE username = 'x_7'"); err != nil {
		t.Fatal(err)
	}
	check(b.expect(200, "", "PATCH", "/v1/me", map[string]string{"name": "X"}), "MyX", "X")
}

func TestSignIn(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	b := f.browser()
	b.expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in", credentials("wrong password"))
	b.expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in",
		map[string]string{"email": "nobody@myx.example", "password": password})
	b.expect(200, "", "POST", "/v1/auth/sign-in",
		map[string]string{"email": strings.ToUpper(email), "password": password})
	b.expect(200, "", "GET", "/v1/me", nil)
}

// oldHash is a hash of password from when the settings were weaker.
func oldHash(password string) string {
	return encodeHash(password, argonParams{memoryKiB: 8 * 1024, time: 1, threads: 1})
}

func (f *fixture) setHash(hash string) {
	f.t.Helper()
	if _, err := f.pool.Exec(f.t.Context(), "UPDATE identity.users SET password_hash = $1", hash); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) storedHash() (hash string) {
	f.t.Helper()
	if err := f.pool.QueryRow(f.t.Context(), "SELECT password_hash FROM identity.users").Scan(&hash); err != nil {
		f.t.Fatal(err)
	}
	return hash
}

func TestSignInUpgradesOldHashes(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	old := oldHash(password)
	f.setHash(old)

	// A wrong password must not touch the hash.
	f.browser().expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in", credentials("wrong password"))
	if f.storedHash() != old {
		t.Fatal("a failed sign-in changed the hash")
	}

	f.browser().expect(200, "", "POST", "/v1/auth/sign-in", credentials(password))
	upgraded := f.storedHash()
	if needsUpgrade(upgraded) {
		t.Fatalf("not upgraded: %s", upgraded)
	}

	// The new hash works, and an up-to-date hash is left alone.
	f.browser().expect(200, "", "POST", "/v1/auth/sign-in", credentials(password))
	if f.storedHash() != upgraded {
		t.Error("hashed again although the settings already match")
	}
}

func TestUpgradeDoesNotUndoAPasswordReset(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	old := oldHash(password)
	f.setHash(old)
	user, err := f.service.db.GetUserByEmail(t.Context(), email)
	if err != nil {
		t.Fatal(err)
	}

	// The reset lands after sign-in read the old hash, before it saves.
	reset := encodeHash("a brand new password", defaultParams)
	f.setHash(reset)
	if err := f.service.upgradeHash(t.Context(), user.ID, password, old); err != nil {
		t.Fatal(err)
	}
	if f.storedHash() != reset {
		t.Error("the upgrade brought the old password back")
	}
}

func TestBruteForceIsLimitedPerAccount(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	b := f.browser()
	for range 5 {
		b.expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in", credentials("wrong password"))
	}
	// Even the right password waits, or the limit would confirm a guess.
	res := b.expect(429, "rate-limited", "POST", "/v1/auth/sign-in", credentials(password))
	if res.header.Get("Retry-After") != "30" {
		t.Errorf("Retry-After = %q, want 30", res.header.Get("Retry-After"))
	}
}

func TestParallelGuessesCannotOutrunTheLimit(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	var wg sync.WaitGroup
	statuses := make(chan int, 15)
	for range 15 {
		wg.Go(func() { statuses <- f.browser().do("POST", "/v1/auth/sign-in", credentials("wrong password")).status })
	}
	wg.Wait()
	close(statuses)
	checked := 0
	for status := range statuses {
		if status == 401 {
			checked++
		}
	}
	if checked != 5 {
		t.Errorf("%d guesses were checked, want 5", checked)
	}
}

func TestSignInIsLimitedPerIP(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	for i := range 40 {
		// A new account each time, so only the IP limit can stop it.
		body := map[string]string{"email": strings.Repeat("a", i+1) + "@myx.example", "password": password}
		if b.do("POST", "/v1/auth/sign-in", body).status == 429 {
			return
		}
	}
	t.Error("40 accounts tried from one address without a 429")
}

func TestVerifyEmail(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.signUp()
	first := f.lastToken("verify-email")
	b.expect(202, "", "POST", "/v1/auth/verify-email/resend", nil)
	second := f.lastToken("verify-email")

	verify := func(status int, code, token string) {
		t.Helper()
		f.browser().expect(status, code, "POST", "/v1/auth/verify-email", map[string]string{"token": token})
	}
	verify(422, "invalid-token", first) // replaced by the second
	verify(204, "", second)
	verify(422, "invalid-token", second) // works once
	if !b.expect(200, "", "GET", "/v1/me", nil).EmailVerified {
		t.Error("still unverified")
	}
}

func TestPasswordReset(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.signUp()
	const newPassword = "a brand new password"
	verifyToken := f.lastToken("verify-email")
	f.browser().expect(202, "", "POST", "/v1/auth/password-reset", map[string]string{"email": email})
	token := f.lastToken("reset-password")

	confirm := func(status int, code, token, password string) {
		t.Helper()
		f.browser().expect(status, code, "POST", "/v1/auth/password-reset/confirm",
			map[string]string{"token": token, "password": password})
	}
	confirm(422, "invalid-token", verifyToken, newPassword) // another purpose
	confirm(422, "invalid-password", token, "short")        // does not burn the link
	confirm(204, "", token, newPassword)
	confirm(422, "invalid-token", token, newPassword)

	b.expect(401, "unauthenticated", "GET", "/v1/me", nil) // old sessions end
	b.expect(401, "invalid-credentials", "POST", "/v1/auth/sign-in", credentials(password))
	b.expect(200, "", "POST", "/v1/auth/sign-in", credentials(newPassword))
}

func TestPasswordResetDoesNotRevealAccounts(t *testing.T) {
	f := newFixture(t)
	f.browser().expect(202, "", "POST", "/v1/auth/password-reset", map[string]string{"email": "nobody@myx.example"})
	jobstest.Wait(f.t, f.pool)
	if len(f.outbox.sent) != 0 {
		t.Errorf("sent %+v", f.outbox.sent)
	}
}

func TestExpiredTokensAreRefused(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.signUp()
	token := f.lastToken("verify-email")
	for _, table := range []string{"auth_sessions", "email_tokens"} {
		if _, err := f.pool.Exec(t.Context(), "UPDATE identity."+table+" SET expires_at = now()"); err != nil {
			t.Fatal(err)
		}
	}
	b.expect(401, "unauthenticated", "GET", "/v1/me", nil)
	b.expect(422, "invalid-token", "POST", "/v1/auth/verify-email", map[string]string{"token": token})
}

func TestSecretsAreStoredHashed(t *testing.T) {
	f := newFixture(t)
	b := f.browser()
	b.signUp()
	req, _ := http.NewRequest("GET", f.url, nil)
	session := b.client.Jar.Cookies(req.URL)[0].Value
	for _, secret := range []string{session, f.lastToken("verify-email"), password} {
		var found bool
		err := f.pool.QueryRow(t.Context(), `
			SELECT EXISTS (SELECT FROM identity.auth_sessions s WHERE s.token_hash = convert_to($1, 'UTF8'))
			    OR EXISTS (SELECT FROM identity.email_tokens e WHERE e.token_hash = convert_to($1, 'UTF8'))
			    OR EXISTS (SELECT FROM identity.users u WHERE strpos(u.password_hash, $1) > 0)
			    OR EXISTS (SELECT FROM platform.river_job j WHERE strpos(j.args::text, $1) > 0)`, secret).Scan(&found)
		if err != nil {
			t.Fatal(err)
		}
		if found {
			t.Error("a secret is stored in clear")
		}
	}
}

func TestAnEmailIsSentAgainAfterAFailure(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	first := f.lastToken("verify-email")
	// The provider took the email, but the worker died before it was marked
	// as sent. The second one replaces the first.
	if _, err := f.pool.Exec(t.Context(),
		"UPDATE platform.river_job SET state = 'available', finalized_at = NULL"); err != nil {
		t.Fatal(err)
	}
	second := f.lastToken("verify-email")
	if first == second {
		t.Fatal("not sent again")
	}
	f.browser().expect(204, "", "POST", "/v1/auth/verify-email", map[string]string{"token": second})
}

func TestUsernames(t *testing.T) {
	f := newFixture(t)
	f.browser().signUp()
	user, err := f.service.db.GetUserByEmail(t.Context(), email)
	if err != nil {
		t.Fatal(err)
	}
	gone := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	usernames, err := f.service.Usernames(t.Context(), []pgtype.UUID{user.ID, gone})
	if err != nil || len(usernames) != 1 || usernames[user.ID] != "Kim" {
		t.Errorf("usernames = %v, %v", usernames, err)
	}
}
