# MyX Core

Go + PostgreSQL + Redis. Built so far: the typing-core port, accounts, synced preferences, verified typing runs, ranked runs, leaderboards and live races (Phases 0–6); the rest is the agreed shape. The architecture, the database analysis and the phased roadmap are in [docs/BACKEND.md](../../docs/BACKEND.md). The client ↔ API flows are in [docs/DATA_FLOW.md](../../docs/DATA_FLOW.md).

## Run it

```bash
docker compose -f ../../deploy/docker-compose.yml up -d
goose -dir migrations postgres "postgres://myxtreme:1234@localhost:5432/myx" up
go run ./cmd/api
go run ./cmd/realtime   # in another terminal, for live races
```

Then `pnpm dev` from the root: the app forwards `/v1` to port 8080. Emails go to the API's log, so verification and reset links are there. The API also runs the background jobs; to run them in a process of their own, start it with `RUN_WORKER=false` and add `go run ./cmd/worker`.

With a `.env` (see `.env.example`) the driver and URL come from there: run `goose up`, or add `-env=none` to the command above.

`go test ./...` skips the database tests unless `TEST_DATABASE_URL` is set, and those with leaderboards, race tickets or shared rate limits unless `TEST_REDIS_URL` is too (`redis://localhost:6379`). Each one creates and drops a database of its own, and deletes its own Redis keys, so the development ones are safe to use.

After changing `api/openapi.yaml`, run `pnpm --filter @myx/shell generate`; after changing a query or migration, `pnpm --filter @myx/core generate`.

| Variable | Development default | Meaning |
|---|---|---|
| `APP_ENV` | `development` | `production` refuses to start unless everything below except the ports, `RUN_WORKER` and `TRUST_PROXY` is set |
| `PORT`, `REALTIME_PORT` | `8080`, `8081` | of `cmd/api` and `cmd/realtime` |
| `DATABASE_URL` | the compose database | |
| `REDIS_URL` | the compose Redis | while it is unreachable there are no leaderboards or live races, and each process counts rate limits for itself |
| `RUN_WORKER` | on | `false` leaves the background jobs to `cmd/worker`. Without either, no email is sent |
| `APP_URL` | `http://localhost:5173` | where emailed links point; `https` also makes the cookie `Secure` |
| `REALTIME_URL` | `ws://localhost:8081/rt` | where the app opens its WebSocket for a live race; `wss` in production |
| `TRUST_PROXY` | off | `true` behind our own proxy: rate limits then use `X-Forwarded-For` |
| `SMTP_ADDR`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | emails go to the log | the email provider, over STARTTLS (port 587) |

## Responsibilities

- Accounts and synced preferences. The server stores each app's document without looking inside; a new key goes in `openapi.yaml` and in `internal/profile/service.go`.
- Typing runs: the client uploads the **raw `TypingSession`** (events), never computed metrics. The API validates it, replays it and recomputes the metrics itself, so a client cannot alter its numbers.
- History, personal bests, daily progress, and leaderboards of ranked runs, whose passages the server issues.
- Live races (the realtime binary): private rooms and quick matches, over WebSockets.
- Later the practice coach's skill profiles (the worker).

## One Go module, several binaries

| Binary | What it runs | Phase |
|---|---|---|
| `cmd/api` | the core HTTP API for every MyX app | 0 |
| `cmd/worker` | the background jobs (DATA_FLOW §14), which `cmd/api` also runs unless told not to; later recompute and skill profiles | 5 |
| `cmd/realtime` | the live races: a WebSocket for every player, and the rooms in its memory | 6 |

The Docker image holds the API (its entrypoint), `/worker`, `/realtime`, and the migrations with the tool that runs them (`/goose -dir /migrations up`). How it runs in production is in [deploy/production](../../deploy/production/README.md). Each binary deploys on its own. They share code through `internal/`, so the Go port of `@myx/typing-core` exists once.

## Planned layout

```
cmd/api/  cmd/worker/  cmd/realtime/
internal/app/          builds the modules, the same for every binary
internal/platform/     config, HTTP rules, email, rate limits (Redis), jobs (River),
                       and the test helpers dbtest, redistest and jobstest
internal/identity/     accounts, password hashing (argon2id), auth sessions
internal/profile/      synced preferences; profiles later
internal/typing/       Go port of @myx/typing-core: model/, text/, recording/ (with
                       Verify, the replay check), metrics/; jsstr/ (JS string
                       semantics), typingtest/ (golden fixture loader)
                       + ingest/ (the checks on an upload), and the service and
                       handler for uploads, history, personal bests and run tickets
internal/leaderboard/  entries in Postgres, their order in Redis sorted sets
internal/competition/  race tickets (Redis) and the races that are over
                       + room/, one live race room: an actor, so one goroutine owns it
                       + live/, which rooms are open, and the players' WebSockets
internal/coach/        skill profiles, drill generation
internal/content/      library catalog (MyXread)
migrations/            goose SQL migrations
api/openapi.yaml       the HTTP contract shared with the apps
```

Module rules:

- Each module owns one Postgres schema, with its own DB role. No SQL against another module's schema.
- Modules call each other through Go interfaces only, so any module can later become its own service.
- Queries are written for sqlc, next to their module, and are always parameterised.

## Parity with the client

`packages/typing-core/test/fixtures/*.session.json` are real recorded sessions with their expected `*.summary.json`. `internal/typing` must reproduce every summary from its session file exactly, and its replay must rebuild `typed`, every timeline snapshot and the mistakes. Run them as table tests. When the summary changes on purpose, the fixtures and the Go port change in the same commit.

The details ("More") exist only here. Their expected values are in `internal/typing/metrics/testdata`; after an intended change, run `go test ./internal/typing/metrics -update` and review the diff.

## Storage roles

- **PostgreSQL:** one schema per module (`identity`, `profile`, `typing`, `leaderboard`, `platform`, `competition`, `coach`, `content`).
  - `typing.sessions` stays narrow (ids, mode, verdict, metrics JSONB with its `schemaVersion`).
  - The raw record lives in `typing.session_raw` as gzipped JSON, so history lists never load it. Postgres never looks inside, and gzip is about ten times smaller.
- **Redis:** rate limits, leaderboards (sorted sets) and race tickets; later the race room directory and pub/sub. Read caching only after measuring. Everything in Redis can be rebuilt from Postgres, or is over within a minute.
- **Object storage (later):** raw key logs once the database grows, and library book bodies behind a CDN.
- **Logs:** `slog` JSON on stdout → Loki/Grafana, with OpenTelemetry metrics and traces.
- **Analytics:** Postgres tables partitioned by month first, then ClickHouse if analytical queries slow down normal traffic. No Cassandra.
