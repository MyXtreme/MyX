# MyX Core

Go + PostgreSQL, later Redis. Built so far: the typing-core port, accounts, synced preferences and verified typing runs (Phases 0–4); the rest is the agreed shape. The architecture, the database analysis and the phased roadmap are in [docs/BACKEND.md](../../docs/BACKEND.md). The client ↔ API flows are in [docs/DATA_FLOW.md](../../docs/DATA_FLOW.md).

## Run it

```bash
docker compose -f ../../deploy/docker-compose.yml up -d
goose -dir migrations postgres "postgres://myxtreme:1234@localhost:5432/myx" up
go run ./cmd/api
```

Then `pnpm dev` from the root: the app forwards `/v1` to port 8080. Emails go to the API's log, so verification and reset links are there.

With a `.env` (see `.env.example`) the driver and URL come from there: run `goose up`, or add `-env=none` to the command above.

`go test ./...` skips the database tests unless `TEST_DATABASE_URL` is set. Each one creates and drops a database of its own, so the development URL above is safe to use.

After changing `api/openapi.yaml`, run `pnpm --filter @myx/shell generate`; after changing a query or migration, `pnpm --filter @myx/core generate`.

| Variable | Development default | Meaning |
|---|---|---|
| `APP_ENV` | `development` | `production` refuses to start unless everything below except `PORT` and `TRUST_PROXY` is set |
| `PORT` | `8080` | |
| `DATABASE_URL` | the compose database | |
| `APP_URL` | `http://localhost:5173` | where emailed links point; `https` also makes the cookie `Secure` |
| `TRUST_PROXY` | off | `true` behind our own proxy: rate limits then use `X-Forwarded-For` |
| `SMTP_ADDR`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | emails go to the log | the email provider, over STARTTLS (port 587) |

## Responsibilities

- Accounts and synced preferences. The server stores each app's document without looking inside; a new key goes in `openapi.yaml` and in `internal/profile/service.go`.
- Typing runs: the client uploads the **raw `TypingSession`** (events), never computed metrics. The API validates it, replays it and recomputes the metrics itself, so a client cannot alter its numbers.
- History and personal bests; later progress aggregates and leaderboards.
- Live races (the realtime binary) and the practice coach's skill profiles (the worker).

## One Go module, several binaries

| Binary | What it runs | Phase |
|---|---|---|
| `cmd/api` | the core HTTP API for every MyX app | 0 |
| `cmd/worker` | River jobs: outbox delivery, rollups, recompute, snapshots, skill profiles | 5 |
| `cmd/realtime` | the WebSocket race server | 6 |

Each binary deploys on its own. They share code through `internal/`, so the Go port of `@myx/typing-core` exists once.

## Planned layout

```
cmd/api/  cmd/worker/  cmd/realtime/
internal/platform/     config, logging, DB pool, Redis, HTTP middleware, session auth, outbox
internal/identity/     accounts, password hashing (argon2id), auth sessions
internal/profile/      synced preferences; profiles later
internal/typing/       Go port of @myx/typing-core: model/, text/, recording/ (with
                       Verify, the replay check), metrics/; jsstr/ (JS string
                       semantics), typingtest/ (golden fixture loader)
                       + ingest/ (the checks on an upload), and the service and
                       handler for uploads, history and personal bests
internal/leaderboard/  Redis sorted sets, periodic snapshots to Postgres
internal/competition/  races, race tickets, results (core's side of realtime)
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

- **PostgreSQL:** one schema per module (`identity`, `profile`, `typing`, `platform`, `competition`, `coach`, `content`).
  - `typing.sessions` stays narrow (ids, mode, verdict, metrics JSONB with its `schemaVersion`).
  - The raw record lives in `typing.session_raw` as gzipped JSON, so history lists never load it. Postgres never looks inside, and gzip is about ten times smaller.
- **Redis:** rate limits, leaderboards (sorted sets), single-use run and race tickets, the race room directory and pub/sub. Read caching only after measuring. Everything in Redis can be rebuilt from Postgres.
- **Object storage (later):** raw key logs once the database grows, and library book bodies behind a CDN.
- **Logs:** `slog` JSON on stdout → Loki/Grafana, with OpenTelemetry metrics and traces.
- **Analytics:** Postgres tables partitioned by month first, then ClickHouse if analytical queries slow down normal traffic. No Cassandra.
