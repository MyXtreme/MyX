# MyX backend: architecture, data and roadmap

The shape of the backend that serves every MyX app, how its data is stored, and the order to build it in.

- **Status:** Phases 0–6 are built: the Go service, the typing-core port, accounts, synced preferences, verified history, ranked runs with leaderboards, and live races. What the V1 release needs is in §8.
- **Related docs:**
  - [DATA_FLOW.md](DATA_FLOW.md) describes the client ↔ API flows: the upload and trust pipeline, preference sync, the HTTP contract and the jobs. "DATA_FLOW §n" below points to its sections.
  - [services/core/README.md](../services/core/README.md) describes the Go module layout.

---

## 1. Decisions at a glance

| Topic | Decision | Why |
|---|---|---|
| Service shape | A modular Go **core**, plus a separate **realtime** service for live races. The **coach** starts as a core module | Apps share the backend through one API contract, which doesn't need separate deployments. Only realtime has a different runtime profile from the start (§2) |
| Main database | **PostgreSQL**, one schema per module | Relational data, transactions, read-heavy load, JSONB, full-text search, pgvector later (§5) |
| Fast shared state | **Redis**, arriving with the features that need it | Rate limits, leaderboards, single-use tickets, race rooms; read caching only after measuring (§5.5) |
| Jobs and events | **River**, a Postgres-backed job queue for Go, whose job table is also the transactional **outbox** | No extra infrastructure; NATS JetStream only when two services consume the same events |
| Logs | `slog` JSON → Loki/Grafana, with OpenTelemetry metrics and traces | Operational logs don't need a database |
| Analytics | Postgres tables partitioned by month, then **ClickHouse** | Append-only data with aggregate queries |
| Cassandra | **Not used** | Built for write volumes and cluster sizes far beyond MyX; poor for ad-hoc queries (§5.6) |
| Auth | Email and password (argon2id), server-side sessions in an `httpOnly` cookie | No tokens in localStorage; OAuth can be added later (§2.4) |
| AI | Rules and statistics first, a small ML model next, an LLM only for language tasks | Weaknesses can be found without an LLM; Python only if serving a model needs it (§7) |

---

## 2. Architecture

```
 MyXtype · MyXread · …   one shared myxApi in @myx/shell (auth, me, prefs);
        │                each app injects its own endpoints
        │ HTTPS /v1/*                        │ WSS /rt/*
        ▼                                    ▼
 ┌──────────────── Edge: Caddy (TLS, routing, body-size caps) ────────────────┐
        ▼                                    ▼
 core  (Go, modular monolith)         realtime (Go service)
  identity · profile · typing ·        lobbies, rooms (one goroutine per room),
  leaderboard · competition ·          live replay, progress broadcast
  content · coach
        │ queued jobs ────► worker (Go: jobs, rollups, skill profiles)
        │                         ┄┄► coach service (FastAPI): only if self-hosted ML needs Python
        ▼                         ┄┄► hosted LLM API: later, for conversation and generated text
 PostgreSQL (one cluster, one schema per module) · Redis · object storage (later)
```

### 2.1 Why a modular core, not one service per domain

Several apps reuse the same backend through one shared API contract:

- Shared routes serve every app: `/v1/auth/*`, `/v1/me`, `/v1/me/preferences`.
- Each app's own routes live under its name: `/v1/typing/*`, later `/v1/reading/*`.

That reuse does not need separate deployments. A part becomes its own service only when it has a different runtime or scaling profile:

- **realtime** does from the start: long-lived WebSockets and in-memory room state.
- **coach** has to earn it (§7). It begins as a core module.
- Any other module can be split out later if it needs its own scaling or release pace (Phase 9).

### 2.2 Module rules

- Each module is `internal/<module>`, with its own Postgres **schema** and its own DB role.
- A module never writes SQL against another module's schema. Modules call each other only through Go interfaces. That interface is the cut line if a module later becomes a service.
- One exception, in migrations only: a table of user data references `identity.users (id) ON DELETE CASCADE`, so deleting an account deletes its data. Splitting the module out later means dropping that constraint.
- One Go module builds several binaries: `cmd/api`, `cmd/worker` and `cmd/realtime`. They share `internal/typing`, the Go port of `@myx/typing-core`, because realtime replays keystrokes too. Each binary deploys on its own: separate services, no copied code.

### 2.3 Communication between services

| Kind | How |
|---|---|
| Inside core | plain Go calls through module interfaces |
| Between services (core, realtime, coach) | internal HTTP/JSON with timeouts; gRPC optional later |
| Asynchronous side effects | a River job, inserted in the same transaction as the change (`InsertTx`), so it exists exactly when the change does. That is what an outbox table is for, so there is no second one. NATS JetStream once two separate services consume the same events |
| Browser → core | session cookie, through Vercel. Vercel adds a secret header, and Caddy lets nothing in without it, so the visitor's address that Vercel passes on can be trusted for rate limits |
| Browser → realtime | a **race ticket** from core: a random string that Redis keeps for a minute, and that is deleted as it is read (§3). It isn't signed: it may count only once, so realtime has to ask Redis anyway, and this way there is no key to guard and replace |
| Service → service | a shared secret or mTLS on the private network |

### 2.4 Auth (identity module)

- Email and password. Only an **argon2id** hash is stored, never the password, not even encrypted.
- Server-side `auth_sessions`; the table stores a hash of each token, not the token.
- Session cookie: `httpOnly`, `Secure`, `SameSite=Lax`. Unsafe methods also need a CSRF header (DATA_FLOW §13).
- Email verification and password reset use one-time tokens that are hashed and expire.
- A user has up to two names:
  - The **username** is public, and the only thing about a user that others ever see. It has 3–20 ASCII letters, digits or underscores and is unique whatever the case. Words that would look official, such as `admin` or `myx`, are reserved (`internal/identity/username.go`) and count as taken. Words such as `settings` are not: a username never becomes an address. If users get pages of their own, those go under `/u/`, or any new page could clash with somebody's username. Because it is public, sign-in asks for the email instead.
  - The **name** is optional and private. Only `/v1/me` returns it, to the user it belongs to. No other module can ask for it: `identity.Service.Usernames` is all they get.
- OAuth (Google, GitHub) later, as `identity.oauth_accounts`.

---

## 3. Live races (realtime service)

Up to 5 players type the same text at the same time, signed in or as guests (`guest-4821`), and the highest net WPM wins, timed from the shared start. There are two ways in:

- **A private room**, by link (`#race=K7M2QX`). Whoever has been there longest is the host, picks what is typed and starts the race, as often as they like. That is a time or a number of words, the host's own included, or a quote of some length.
- **A quick match** with whoever is there, for one race on a quote of 31 to 60 words. It starts 10 seconds after the second player comes, and at once when it is full. Whoever is still alone after 20 seconds races up to 3 recordings of earlier runs near their own speed, if there are any. Users can keep their runs out of them in the settings.

How it works:

1. **Ticket.** `POST /v1/typing/race-tickets`, with the code of a room, without one for a new room, or for a quick match. Core answers with a random string, which Redis keeps for a minute together with the room and the player. Realtime reads and deletes it in one step (`GETDEL`), so it counts once. It lets its holder into that room and is good for nothing else.
2. **Connection.** The browser opens a WebSocket at the ticket's `url` and sends the ticket first. `internal/competition/live` has the **hub**, which knows the open rooms, and a **client** for every connection. A room opens when its first player enters and closes a minute after the last one left, so an old link still works.
3. **The room** is an **actor** (`internal/competition/room`): one goroutine owns everything about it and reads an inbox channel, so nothing needs a lock. One Go process holds thousands of them.
4. **Messages** are JSON, described in `api/openapi.yaml` (`RaceClientMessage`, `RaceServerMessage`). Whenever anything changes, everybody gets the whole state of the room and not just the change. Whoever joins late or comes back therefore needs nothing that was sent before. Only the progress of a race comes separately, 10 times a second.
5. **Clock sync:** 5 ping/pong rounds at first and one every 2 seconds, of which the client uses the quickest. The state says when the race starts, 3 seconds ahead, and both sides time the run from then on.
6. **Keys** come in batches every 60 ms: `{ seq, keys: [{ key, at }] }`. The server replays them through the Go port and sends out **its own** progress figures, so nobody sees what a client merely claims. A key that arrives counts as typed at most a second ago, whatever its `at` says, and a run faster than anyone types (350 WPM) gets no place.
7. **Dropped connections.** The seat is kept for 10 seconds. A client that comes back reads in the state which batch arrived last and sends the rest.
8. **Nobody holds up a room.** A send never waits: a player whose connection can't keep up counts as dropped. A racer who types nothing for 30 seconds is out.
9. **The runs** go the way of every other run. At the start, each signed-in player gets a run ticket for the race's text, and the client uploads its own record with it (DATA_FLOW §9.5). So a live race needs no second pipeline, and a run isn't lost when its connection was. On random words of the usual lengths it can rank.
10. **The race** goes into the `competition` schema: its mode, the number of players, and the place of each signed-in one. Race and run find each other by the ticket, which is how the history knows "2nd of 4". Of guests nothing is stored.

Recordings are those runs too. `typing.Service.Opponents` picks a quote that others have typed, and the room types their keys again at the times they were typed.

Start with one instance and in-memory rooms. For several instances, add a Redis room directory and pub/sub, or route connections by room: the ticket's `url` can name the instance.

---

## 4. Fairness and anti-cheat

The client is never trusted. Everything it sends is checked again on the server.

| Threat | Defense |
|---|---|
| Edited metrics, forged results | Upload raw events only. The server replays them and recomputes the metrics (DATA_FLOW §9.3, stages 3–7) |
| The user edits their own outgoing traffic | TLS stops third parties, not the user. Signing on the client doesn't help, because the key ships inside the client. The only defense is that the server trusts nothing and replays everything |
| Bots and scripted input | Plausibility scoring (stage 6). In races, also claimed timing against arrival timing. A flagged run is stored but not ranked |
| Re-sending an old good run | Single-use, expiring tickets; the server issues the passage (DATA_FLOW §9.5). Only ranked runs have them: in the user's own history a copy under a new id counts as another run |
| Clock manipulation | Metrics use elapsed time; a wall clock that disagrees with it flags the run; in races the server clock is the truth |
| SQL injection | Only sqlc-generated, parameterised queries; no SQL built from strings |
| Oversized or malformed payloads | Body and array size caps, strict OpenAPI schema, `recordVersion` |
| Brute force, credential stuffing | argon2id; rate limits per IP and per account; growing backoff |
| XSS stealing sessions | `httpOnly` cookies, a Content Security Policy, usernames of plain letters, digits and underscores |

---

## 5. Database

### 5.1 Read or write?

| Workload | Kind | How often | Is the user waiting? |
|---|---|---|---|
| Boot and sign-in: me, preferences, bests, recent history | read | every app open | **yes** |
| Leaderboards | read | very hot | **yes** |
| Library catalog and passages (MyXread) | read | hot, and growing | **yes** |
| History list, past run | read | occasional | yes |
| Session upload | insert only, about 10 KB gzipped | once per run | **no**: the outbox sends it, and local results already show (DATA_FLOW §9.1) |
| Preference change, reading position | small upsert | debounced | no |
| Live race keystrokes | **no database**: realtime's memory. The run is stored once, at its end | 10–20 per second per player | **yes, milliseconds** |
| Logs and analytics events | append-only | high | no |

- By request count the database is **read-heavy**, likely 10 to 50 reads per write.
- By bytes, session uploads are most of what is written.
- The time-critical paths are the sign-in reads and the live race, and the race never touches the database.
- Writes are latency-tolerant on purpose, through the client outbox.

### 5.2 Why PostgreSQL

- The data is relational (users → sessions → bests → races → participants) and needs transactions: a session, its bests and its aggregates commit together.
- JSONB fits raw events and preference documents.
- Read-heavy work suits it: indexes and the buffer cache serve hot rows from RAM, and read replicas can come later.
- Built-in full-text search (`tsvector`, `pg_trgm`) is enough for the library at first.
- `pgvector` can later hold the coach's embeddings in the same database.
- Mature Go tooling: `pgx` (driver), `sqlc` (typed queries), `goose` (migrations).

### 5.3 Schemas

| Schema | Main tables | Phase |
|---|---|---|
| `identity` | `users`, `auth_sessions`, `email_tokens` (later `oauth_accounts`) | 2 |
| `profile` | `preferences(user_id, key, value jsonb, updated_at)`; `profiles` once there is more to store than the names in `identity.users` | 3 |
| `typing` | `sessions`, `session_raw`, `personal_bests`, `daily_progress`, `run_tickets`, `settings` | 4–6 |
| `leaderboard` | `entries` | 5 |
| `platform` | River's tables: the jobs, which are also the outbox | 5 |
| `competition` | `races`, `race_participants` | 6 |
| `coach` | `skill_profiles` | 7 |
| `content` | works, passages, reading progress | 8 |

Preference keys stay separate documents (`shell.preferences`, `myxtype.typingPrefs`), so one app's preferences never overwrite another's (DATA_FLOW §12).

### 5.4 Keeping reads fast

- **Keep raw key logs out of hot tables.** `typing.sessions` stays narrow: ids, config, metrics, verdict. The compressed raw log goes in `typing.session_raw`, so history lists never load it. Later the raw logs move to object storage (S3 or R2; MinIO locally), keyed by session id.
- **Keyset pagination:** `WHERE (finished_at, id) < $cursor`, with an index on `(user_id, finished_at DESC, id DESC)`. By the time the run ended, not when it arrived: a run typed offline belongs where it was typed.
- **Precompute** `personal_bests` and `daily_progress`, so a profile reads a few rows instead of every session.
- **Partition** sessions by month only once the table reaches tens of millions of rows.

**Storage estimate**, measured on the golden fixtures:

- A 5-second run is about 10 KB of JSON, or 1.1 KB gzipped.
- A 60-second run is about 6–12 KB compressed.
- 1,000 daily users × 30 runs is about 300 MB a day, roughly 110 GB a year.

At that size, retention (DATA_FLOW §14) and object storage matter more than the choice of database.

### 5.5 Redis

Redis arrives with the features that need it, not only as a late optimisation. It is never the only copy of anything: every Redis structure can be rebuilt from Postgres.

| Use | Phase |
|---|---|
| Rate limits. While Redis is away each process counts for itself | 2 → 5 |
| Leaderboards: a sorted set per board and period holds the order, Postgres the entries (below) | 5 |
| Single-use race tickets. Run tickets are in Postgres: using one and storing its run is one transaction, and a crash in between would cost the user the run | 6 |
| Race room directory, pub/sub | with a second realtime instance (§3) |
| Cache-aside for hot reads (profile, catalog) | 9, only after measuring |

**How a board stays right.** A ranked run is written to Postgres first (`leaderboard.entries`, one row per user, board and period) and then to Redis. Nothing has to be snapshotted, and a wiped Redis loses nothing: a sorted set without its `complete` mark is rebuilt by the next reader. Both writes only ever raise a user's speed (`WHERE excluded.wpm > entry.wpm`, `ZADD GT`), so they can be repeated, arrive late or cross a rebuild without undoing anything. Sets expire after a day, which also clears out deleted accounts.

### 5.6 Logs and analytics (and why not Cassandra)

Cassandra is built for very high write volume across many nodes, with access patterns fixed in advance. It needs at least 3 nodes plus JVM and compaction tuning, and it handles ad-hoc queries poorly. "Logs" here are two different things, and neither needs it:

- **Operational logs** (what the services did): JSON on stdout from Go `slog` → Loki/Grafana, plus OpenTelemetry metrics and traces.
- **Domain events** for analytics and AI training (per-run features, per-bigram statistics, practice outcomes): a Postgres table partitioned by month first, then ClickHouse once analytical queries start to slow down normal traffic.

---

## 6. Repo layout

```
services/
  api/                Go module: cmd/{api,worker,realtime}
                      internal/{platform,identity,profile,typing,leaderboard,competition,coach,content}
                      migrations/, api/openapi.yaml
  coach/              FastAPI, only if Phase 7 needs Python at runtime
deploy/               docker-compose.yml for development; production/ for the server
```

See [services/core/README.md](../services/core/README.md) for what each package holds.

---

## 7. The coach and AI

The coach powers the **practice** activity: it finds the user's weak spots and builds drills for them.

**Start with the data, not the model (Phase 7a, Go, no ML):**

- After each accepted session, the worker updates a per-user **skill profile** in `coach.skill_profiles`:
  - error rate and latency per key and per bigram;
  - mistake types (from `mistakeEvent` and the keystroke classifier);
  - hesitation (pauses);
  - how accuracy holds up over a run.
- Each value is smoothed so recent runs count more.
- A rule-based drill generator builds practice text weighted toward the weak keys and bigrams.
- Raw sessions are stored, so any later model can be trained on the whole history.

**An LLM is not needed for skill modelling.** Finding weaknesses and choosing drills works well with clearly formatted features (the profile above) and a simple model:

- smoothed statistics or Bayesian estimates per key and bigram;
- logistic regression or gradient boosting to predict errors;
- a bandit to choose which drill to try next.

**An LLM fits language tasks, later:**

- talking with the user about their results ("you slow down on *th* after punctuation");
- writing natural practice text that contains the target bigrams;
- writing adjusted tests.

Give the LLM the skill-profile summary, not raw keystrokes. A hosted LLM API can be called straight from the Go coach module, so this needs no Python either.

**Python only to train models, or to serve one that needs Python at runtime:**

- Go is weak for *training* but fine for *inference*. A logistic regression is a dot product over stored coefficients. Larger models can be exported to ONNX and run through ONNX Runtime's Go bindings.
- Recommended path: train offline in Python notebooks, export the coefficients or an ONNX file, and run them in Go.
- Add a FastAPI service (`services/coach`) only if serving really needs Python libraries.
- Deployment weight: a slim FastAPI image with scikit-learn or ONNX Runtime stays at a few hundred MB. PyTorch makes it far heavier, especially with GPU support; keep it out of the serving image unless a large model is self-hosted.

**Rules for any coach service:**

- Core calls it with a timeout and falls back to the 7a rules, so practice never breaks.
- "Adjusts to the user" means the profile is an **input** to a shared model and is updated after every session. There is no separate fine-tuned model per user.

---

## 8. Roadmap

A phase starts when the previous phase's *done when* holds. New infrastructure arrives only with the feature that needs it. Phases 0 and 1 can run side by side: the port needs no database.

### V1: MyXtype with a backend

**Phase 0: foundation**

- Build:
  - The Go module in `services/core`: `cmd/api` with `/healthz`, config from env, `slog` JSON logs, graceful shutdown.
  - `deploy/docker-compose.yml` with Postgres 18 and Redis.
  - goose migrations and sqlc.
  - An `openapi.yaml` skeleton, with TypeScript types generated by `openapi-typescript`.
  - CI: `go vet`, `go test`, golangci-lint.
  - A `services/core/package.json` (and `services/*` in `pnpm-workspace.yaml`) so `pnpm check` also runs `go test`.
- Done when: `docker compose up` and `curl /healthz` work, and CI is green.
- Learn: Go project layout, migrations, containers.

**Phase 1: parity port**

- Build:
  - `internal/typing`: the Go port of `core/metrics/` and `core/recording/` (`wordInput`, `keyCapture`, `counters`, `classifyKeystroke`), plus the `core/text/` helpers they call.
  - `recording.Verify`: replays the key log and checks it against the rest of the upload (DATA_FLOW §9.3 stage 5).
  - Table tests over the golden fixtures in `packages/typing-core/test/fixtures`.
  - Client, in its own commit: `recordVersion` in the `TypingSession` header, and every key logged in `keyEvent` (DATA_FLOW §17).
- Done when: `go test ./internal/typing/...` passes. That is, every `*.session.json` reproduces its `*.summary.json` exactly, and replay rebuilds the key events, `typed`, every snapshot and the mistakes.
- Learn: deterministic code. The traps:
  - JS indexes strings in UTF-16 units and Go in bytes; the port indexes `jsstr.String`.
  - JS `\s` and Go `unicode.IsSpace` are different sets; use `jsstr.IsSpace`.
  - Go `int / int` truncates; JS doesn't.
  - On arm64 Go may fuse `x*y+z` into one rounding; write `float64(x*y)+z` (see the `metrics` package doc).
  - Rounding is not a trap here: the client rounds times before upload and the server never rounds.

**Phase 2: identity**

- Build:
  - The `identity` schema.
  - Sign-up, sign-in, sign-out and `GET /v1/me`, with argon2id, the session cookie, CSRF and an in-process rate limiter.
  - Client: the `myxApi` base in `packages/shell/src/api/myxApi.ts`, `getMe`, and sign-in UI in the shell (DATA_FLOW §13).
  - Email: the link goes to the log in development, and through a transactional email provider in production.
- Done when: you can sign up, reload and still be signed in, and a brute-force attempt gets 429.

**Phase 3: profile and preferences sync**

- Build:
  - The `profile` schema; `GET` and `PUT /v1/me/preferences`.
  - Client: `preferencesHydrated` and the sync listener (DATA_FLOW §12).
- Done when: a theme changed in browser A shows up in browser B after sign-in.

**Phase 4: session ingestion and history (the trust pipeline)**

- Build:
  - The `typing` schema: `sessions`, `session_raw`, `personal_bests`.
  - `POST /v1/typing/sessions`: DATA_FLOW §9.3 stages 1–5 and 7–9, a first stage 6 with 2–3 simple rules, and idempotency.
  - Client: the submission flow and outbox (DATA_FLOW §9.1).
  - Client: the server's summary replaces the local one, with a "verified" tag, and "More" shows the details (DATA_FLOW §9.4).
  - History with keyset pagination, and the past-run card.
- Done when:
  - a run gets the "verified" badge;
  - an offline run uploads on reconnect;
  - a tampered payload gets 422.

**V1 release: deploy and observe**

- Decided 2027-01-02: one server on Oracle Cloud's free tier, with Postgres on it, nightly backups to object storage, and an outside monitor that sends an email when the API is down or a backup is missing. The files are in [deploy/production](../deploy/production/README.md) and run on any small Linux server.
- Build:
  - Caddy at the edge.
  - Automated backups, and a script that tests them.
  - Later: OpenTelemetry → Grafana (metrics, logs, traces).
- Done when: the app is live with accounts, sync and verified history, and a backup has been restored successfully at least once.

### After V1

**Phase 5: worker, Redis, leaderboards, solo ranked**

- Build:
  - `cmd/worker` on River. Jobs queued with each accepted run update `daily_progress` and the leaderboard; emails are jobs too, and retried. Bests stay in the upload's own transaction, because the answer says whether the run is one.
  - The API runs the same jobs in its own process unless `RUN_WORKER=false`, so a small deployment needs no second one.
  - Redis: rate limits move here; daily, weekly and all-time leaderboards as sorted sets (§5.5).
  - Run tickets for solo `compete` (DATA_FLOW §9.5), and the Race activity in MyXtype.
  - One board per mode (15, 30 or 60 seconds; 25, 50 or 100 words; the same punctuation, numbers and uppercase), ranked by WPM alone. Lengths never share a board, because a 15-second sprint is faster than a minute by the same person. Accuracy is shown but doesn't rank. `typing.personal_bests` compares the same way.
  - The clean-up jobs (DATA_FLOW §14).
- Done when: a ranked run shows up on the board, and after wiping Redis the board is rebuilt from Postgres.

**Phase 6: realtime races (the first real microservice)**

- Build:
  - `cmd/realtime`, as described in §3: race tickets and the `competition` schema in `internal/competition`, the room actor in `room/` (its tests are its specification), the connections in `live/`.
  - Client: `apps/myxtype/src/features/race/room/`, with the lanes of all players, their carets in the text, and the same results as after any run.
  - Quotes from public-domain books and short stories of our own, in `internal/typing/text/passages.json`, grouped by length: short (up to 30 words), medium (60), long (120) and extra long. A quote is only what a test is typed on, as random words are, and not a mode: the test is as many words long as the quote. Runs on one have no personal best and no leaderboard, because a text can be learned by heart. In a test of one's own no quote can be chosen yet: that is what the explore activity will bring.
  - Lengths of the user's own: 5 to 600 seconds or 5 to 500 words. They have a personal best but no leaderboard, where a user would be alone.
- Done when:
  - two browsers race each other;
  - a modified client that claims progress it never typed gets no credit and is flagged;
  - a client that drops mid-race leaves the room working.
- Learn: concurrency, WebSockets, distributed state, auth between services.

**Phase 7: practice coach**

- Build 7a (§7): skill profiles in the worker, a rule-based drill generator, and the `practice` activity.
- Then, in this order:
  1. a small ML model, run in Go;
  2. an LLM for feedback and generated text;
  3. a FastAPI service only if needed.
- Done when (7a): practice serves drills built from the user's own weak spots, and their profile visibly improves over time.

**Phase 8: library (MyXread)**

- Build:
  - The `content` schema, with `tsvector` search.
  - Book bodies in object storage behind a CDN, at immutable URLs that contain a content hash.
  - Reading progress as debounced upserts.
  - The library also supplies typing passages (quotes) and the text for ranked tickets.
- Done when: you can search, open a book, and resume at the same position on another device.

**Phase 9: scale only when a measurement says so**

| Change | Trigger |
|---|---|
| Redis cache-aside | p95 read latency goes over its target |
| Read replica | reads drive the primary's CPU |
| Partition sessions | the table passes tens of millions of rows |
| Raw logs to object storage | database size or backup time grows uncomfortable |
| ClickHouse | analytics queries slow down normal traffic |
| NATS JetStream | two or more services consume the same events |
| Split a module out of core | it needs its own scaling or release pace |
