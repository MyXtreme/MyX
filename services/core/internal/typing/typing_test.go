package typing

import (
	"bytes"
	"compress/gzip"
	"context"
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

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/leaderboard"
	"github.com/MyXtreme/MyX/services/core/internal/platform/dbtest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
	"github.com/MyXtreme/MyX/services/core/internal/platform/redistest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest/ingesttest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const path = "/v1/typing/sessions"

// fixture is the typing module behind real accounts.
type fixture struct {
	pool   *pgxpool.Pool
	redis  *redis.Client
	prefix string
	url    string

	accounts *identity.Service
	runs     *Service
	boards   *leaderboard.Service
	races    races
}

// races stands in for competition.
type races map[pgtype.UUID]Placing

func (r races) Placings(_ context.Context, tickets []pgtype.UUID) (map[pgtype.UUID]Placing, error) {
	found := map[pgtype.UUID]Placing{}
	for _, ticket := range tickets {
		if placing, ok := r[ticket]; ok {
			found[ticket] = placing
		}
	}
	return found, nil
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Parallel()
	pool := dbtest.New(t)
	// Nothing connects to this Redis until a board is read or written.
	return buildFixture(t, pool, jobstest.Queue(t, pool), redis.NewClient(&redis.Options{}), "")
}

// newRankedFixture also has a Redis and a running worker.
func newRankedFixture(t *testing.T) *fixture {
	t.Helper()
	t.Parallel()
	client, prefix := redistest.New(t)
	pool := dbtest.New(t)
	f := buildFixture(t, pool, jobstest.Queue(t, pool), client, prefix)
	jobstest.Run(t, pool, f.boards, f.runs, f.accounts)
	return f
}

func buildFixture(t *testing.T, pool *pgxpool.Pool, queue jobs.Queue, client *redis.Client, prefix string) *fixture {
	t.Helper()
	accounts := identity.NewService(pool, queue, mail.LogSender{}, "https://app.example")
	boards := leaderboard.NewService(pool, queue, client, prefix, accounts)
	over := races{}
	runs := NewService(pool, queue, boards, over)
	guard := identity.NewHandler(accounts, ratelimit.InProcess(), false, false)
	mux := http.NewServeMux()
	guard.Routes(mux)
	NewHandler(runs, ratelimit.InProcess(), guard.RequireUser).Routes(mux)
	server := httptest.NewServer(httpx.Guard(mux))
	t.Cleanup(server.Close)
	return &fixture{
		pool: pool, redis: client, prefix: prefix,
		accounts: accounts, runs: runs, boards: boards, races: over, url: server.URL,
	}
}

// user is a browser, signed in to its own account when it has a name.
type user struct {
	t      *testing.T
	f      *fixture
	client *http.Client
}

func (f *fixture) user(t *testing.T, name string) *user {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u := &user{t, f, &http.Client{Jar: jar}}
	if name != "" {
		body := fmt.Sprintf(`{"email": "%s@myx.example", "username": "%s", "password": "correct horse battery"}`, name, name)
		if status, answer := u.send("POST", "/v1/auth/sign-up", []byte(body), false); status != 201 {
			t.Fatalf("sign up = %d %s", status, answer)
		}
	}
	return u
}

func (u *user) send(method, path string, body []byte, zipped bool) (status int, answer []byte) {
	u.t.Helper()
	if zipped {
		var out bytes.Buffer
		w := gzip.NewWriter(&out)
		_, _ = w.Write(body)
		_ = w.Close()
		body = out.Bytes()
	}
	req, err := http.NewRequest(method, u.f.url+path, bytes.NewReader(body))
	if err != nil {
		u.t.Fatal(err)
	}
	req.Header.Set(httpx.CSRFHeader, "1")
	if zipped {
		req.Header.Set("Content-Encoding", "gzip")
	}
	res, err := u.client.Do(req)
	if err != nil {
		u.t.Error(err) // not Fatal: some tests send from other goroutines
		return 0, nil
	}
	defer func() { _ = res.Body.Close() }()
	answer, err = io.ReadAll(res.Body)
	if err != nil {
		u.t.Error(err)
	}
	return res.StatusCode, answer
}

func payload(t *testing.T, session any) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{"session": session})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// wantError sends the request and checks the status and the error code.
func (u *user) wantError(status int, code, method, path string, body []byte) {
	u.t.Helper()
	got, answer := u.send(method, path, body, false)
	var failure httpx.Error
	_ = json.Unmarshal(answer, &failure)
	if got != status || failure.Code != code {
		u.t.Errorf("%s %s = %d %s, want %d %s", method, path, got, answer, status, code)
	}
}

func decode[T any](t *testing.T, status int, answer []byte, want int) (value T) {
	t.Helper()
	if status != want {
		t.Fatalf("status = %d %s, want %d", status, answer, want)
	}
	if err := json.Unmarshal(answer, &value); err != nil {
		t.Fatalf("%v in %s", err, answer)
	}
	return value
}

func (u *user) submit(run ingesttest.Run) Run {
	u.t.Helper()
	status, answer := u.send("POST", path, payload(u.t, ingesttest.Record(run)), true)
	return decode[Run](u.t, status, answer, 201)
}

type page struct {
	Items []Run
	Next  *string
}

func (u *user) history(cursor string) page {
	u.t.Helper()
	status, answer := u.send("GET", path+"?cursor="+cursor, nil, false)
	return decode[page](u.t, status, answer, 200)
}

// id numbers the test runs, in the form crypto.randomUUID() gives.
func id(n int) string { return fmt.Sprintf("0195f000-0000-7000-8000-%012d", n) }

var noon = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func TestSignedOut(t *testing.T) {
	u := newFixture(t).user(t, "")
	u.wantError(401, "unauthenticated", "POST", path, payload(t, ingesttest.Record(ingesttest.Run{})))
	u.wantError(401, "unauthenticated", "GET", path, nil)
	u.wantError(401, "unauthenticated", "GET", path+"/"+id(1), nil)
}

func TestARunIsStoredWithTheServersNumbers(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	session := ingesttest.Record(ingesttest.Run{ID: id(1), EndedAt: noon.UnixMilli()})
	status, answer := u.send("POST", path, payload(t, session), true)
	run := decode[Run](t, status, answer, 201)

	finished, err := metrics.ValidateSession(session)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(metrics.ComputeMetrics(finished), run.Metrics); diff != "" {
		t.Errorf("metrics (-want +got):\n%s", diff)
	}
	if run.ID != id(1) || !run.FinishedAt.Equal(noon) || run.Verdict != Accepted || !run.PersonalBest {
		t.Errorf("run = %+v", run)
	}

	// The same run everywhere, and the record exactly as it was sent.
	if diff := cmp.Diff(page{Items: []Run{run}}, u.history("")); diff != "" {
		t.Errorf("history (-want +got):\n%s", diff)
	}
	type past struct {
		Run     Run
		Session model.TypingSession
	}
	status, answer = u.send("GET", path+"/"+id(1), nil, false)
	if diff := cmp.Diff(past{run, session}, decode[past](t, status, answer, 200)); diff != "" {
		t.Errorf("past run (-want +got):\n%s", diff)
	}
}

func TestARetryStoresNothingNew(t *testing.T) {
	f := newFixture(t)
	u := f.user(t, "kim")
	body := payload(t, ingesttest.Record(ingesttest.Run{ID: id(1)}))
	answers := make([]string, 8)
	var wg sync.WaitGroup
	for i := range answers {
		wg.Go(func() {
			status, answer := u.send("POST", path, body, true)
			answers[i] = fmt.Sprint(status, string(answer))
		})
	}
	wg.Wait()
	for _, answer := range answers {
		if answer != answers[0] || !strings.HasPrefix(answer, "201") {
			t.Errorf("answer = %s, want %s", answer, answers[0])
		}
	}
	if got := len(u.history("").Items); got != 1 {
		t.Errorf("%d runs stored", got)
	}
	f.user(t, "ada").wantError(409, "session-conflict", "POST", path, body)
}

func TestRejectedRunsAreNotStored(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	record := func(change func(s *model.TypingSession)) []byte {
		s := ingesttest.Record(ingesttest.Run{})
		change(&s)
		return payload(t, s)
	}
	tests := []struct {
		name, code string
		status     int
		body       []byte
	}{
		{"numbers edited", "inconsistent-session", 422, record(func(s *model.TypingSession) { s.Body.TimeLine[2].CorrectChars += 10 })},
		{"time edited", "invalid-session", 422, record(func(s *model.TypingSession) {
			s.Body.TimeLine = s.Body.TimeLine[:len(s.Body.TimeLine)/2]
		})},
		{"id is not a uuid", "invalid-session", 422, record(func(s *model.TypingSession) { s.Header.ID = new("mine") })},
		{"another version, with fields of its own", "update-client", 422,
			[]byte(`{"session": {"header": {"recordVersion": 2, "mood": "good"}}}`)},
		{"no version", "update-client", 422, []byte(`{"session": {}}`)},
		{"no session", "invalid-session", 422, []byte(`{}`)},
		{"unknown field in the session", "invalid-session", 422,
			bytes.Replace(record(func(*model.TypingSession) {}), []byte(`"header":{`), []byte(`"header":{"wpm":300,`), 1)},
		{"metrics next to it", "invalid-request", 400, []byte(`{"session": {}, "metrics": {}}`)},
		{"too large", "body-too-large", 413, []byte(`{"session": "` + strings.Repeat("a", maxUploadBytes) + `"}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			(&user{t, u.f, u.client}).wantError(tt.status, tt.code, "POST", path, tt.body)
		})
	}
	if got := u.history("").Items; len(got) != 0 {
		t.Errorf("stored %v", got)
	}
}

func TestPersonalBests(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	bests := func() (ids []string) {
		for _, run := range u.history("").Items {
			if run.PersonalBest {
				ids = append(ids, run.ID)
			}
		}
		return ids
	}
	at := func(n int) int64 { return noon.Add(time.Duration(n) * time.Minute).UnixMilli() }

	if !u.submit(ingesttest.Run{ID: id(1), EndedAt: at(1)}).PersonalBest {
		t.Error("the first run is not a best")
	}
	if u.submit(ingesttest.Run{ID: id(2), EndedAt: at(2), GapMs: 200}).PersonalBest {
		t.Error("a slower run is a best")
	}
	if u.submit(ingesttest.Run{ID: id(3), EndedAt: at(3)}).PersonalBest {
		t.Error("an equal run took over")
	}
	if !u.submit(ingesttest.Run{ID: id(4), EndedAt: at(4), GapMs: 100}).PersonalBest {
		t.Error("a faster run is not a best")
	}
	if !u.submit(ingesttest.Run{ID: id(5), EndedAt: at(5), GapMs: 300, Text: ingesttest.Words(50)}).PersonalBest {
		t.Error("the first run of another mode is not a best")
	}
	if diff := cmp.Diff([]string{id(5), id(4)}, bests()); diff != "" {
		t.Errorf("bests (-want +got):\n%s", diff)
	}

	// Neither a scripted run nor one cut short can take it.
	if run := u.submit(ingesttest.Run{ID: id(6), EndedAt: at(6), GapMs: 60, Even: true}); run.Verdict != Flagged || run.PersonalBest {
		t.Errorf("scripted run = %+v", run)
	}
	short := ingesttest.Record(ingesttest.Run{ID: id(7), EndedAt: at(7), GapMs: 60, Typed: ingesttest.Words(15)})
	short.Header.Reason = model.EndExit
	status, answer := u.send("POST", path, payload(t, short), true)
	if run := decode[Run](t, status, answer, 201); run.Verdict != Accepted || run.PersonalBest {
		t.Errorf("run cut short = %+v", run)
	}
	if diff := cmp.Diff([]string{id(5), id(4)}, bests()); diff != "" {
		t.Errorf("bests (-want +got):\n%s", diff)
	}
}

func TestHistoryPages(t *testing.T) {
	f := newFixture(t)
	u, other := f.user(t, "kim"), f.user(t, "ada")
	other.submit(ingesttest.Run{ID: id(99)})
	const total = 2*historyPageSize + 3
	for i := range total {
		// Sent in reverse, and in pairs that end in the same millisecond.
		n := total - i
		u.submit(ingesttest.Run{ID: id(n), EndedAt: noon.Add(time.Duration(n/2) * time.Second).UnixMilli()})
	}

	var got, sizes []string
	for cursor := new(""); cursor != nil; {
		page := u.history(*cursor)
		sizes = append(sizes, fmt.Sprint(len(page.Items)))
		for _, run := range page.Items {
			got = append(got, run.ID)
		}
		cursor = page.Next
		if len(sizes) == 1 { // a new run on top moves nothing between pages
			u.submit(ingesttest.Run{ID: id(50), EndedAt: noon.Add(time.Hour).UnixMilli()})
		}
	}
	var want []string
	for n := total; n >= 1; n-- {
		want = append(want, id(n))
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("order (-want +got):\n%s", diff)
	}
	if fmt.Sprint(sizes) != "[10 10 3]" {
		t.Errorf("page sizes = %v", sizes)
	}
	u.wantError(400, "invalid-request", "GET", path+"?cursor=2", nil)
}

func TestEmptyHistory(t *testing.T) {
	_, answer := newFixture(t).user(t, "kim").send("GET", path, nil, false)
	if got := strings.TrimSpace(string(answer)); got != `{"items":[],"next":null}` {
		t.Errorf("body = %s", got)
	}
}

func TestAFutureClockCountsAsNow(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	run := u.submit(ingesttest.Run{EndedAt: time.Now().Add(48 * time.Hour).UnixMilli()})
	if time.Until(run.FinishedAt).Abs() > time.Minute || run.Verdict != Accepted {
		t.Errorf("finished at %v, %s", run.FinishedAt, run.Verdict)
	}
}

func TestOtherUsersRunsAreNotFound(t *testing.T) {
	f := newFixture(t)
	f.user(t, "kim").submit(ingesttest.Run{ID: id(1)})
	ada := f.user(t, "ada")
	ada.wantError(404, "not-found", "GET", path+"/"+id(1), nil)
	ada.wantError(404, "not-found", "GET", path+"/nonsense", nil)
}

func TestUploadsAreLimited(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	sent := 0
	for ; sent < 100; sent++ {
		if status, _ := u.send("POST", path, []byte(`{"session": {}}`), false); status == 429 {
			break
		}
	}
	// A full outbox (20 runs) gets through at once; a slow machine earns a
	// few more while it sends them.
	if sent < 30 || sent > 60 {
		t.Errorf("%d uploads went through", sent)
	}
	u.wantError(429, "rate-limited", "POST", path, []byte(`{"session": {}}`))
}

func TestDeletingAnAccountDeletesItsRuns(t *testing.T) {
	f := newFixture(t)
	f.user(t, "kim").submit(ingesttest.Run{})
	if _, err := f.pool.Exec(t.Context(), "DELETE FROM identity.users"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"sessions", "session_raw", "personal_bests"} {
		var left int
		if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM typing."+table).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 0 {
			t.Errorf("%d rows left in %s", left, table)
		}
	}
}
