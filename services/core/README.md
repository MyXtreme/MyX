# MyX Core

The backend of every MyX app, in Go, with PostgreSQL and Redis. It keeps accounts, settings, verified typing runs and leaderboards, and runs the live races.

How data moves between the app and this service, and what the server checks, is in [docs/DATA_FLOW.md](../../docs/DATA_FLOW.md). How it runs in production is in [deploy/production](../../deploy/production/README.md).

## Run it

You need [Go](https://go.dev) 1.27+, [Docker](https://www.docker.com) and [goose](https://github.com/pressly/goose). In this folder:

```bash
docker compose -f ../../deploy/docker-compose.yml up -d
goose -dir migrations postgres "postgres://myxtreme:1234@localhost:5432/myx" up
go run ./cmd/api
go run ./cmd/realtime   # in another terminal, for live races
```

Then run `pnpm dev` from the root: the app passes `/v1` on to port 8080. Emails go to the API's log, and the links to confirm an address or reset a password are there.

With a `.env` (see `.env.example`), goose takes the database from there: run `goose up`, or add `-env=none` to the command above to ignore it. The server itself doesn't read `.env`.

| Variable | In development | Meaning |
|---|---|---|
| `APP_ENV` | `development` | `production` doesn't start unless everything below is set, except the ports, `RUN_WORKER` and `TRUST_PROXY` |
| `PORT`, `REALTIME_PORT` | `8080`, `8081` | of `cmd/api` and `cmd/realtime` |
| `DATABASE_URL` | the compose database | |
| `REDIS_URL` | the compose Redis | while it can't be reached there are no leaderboards and no live races, and each process counts rate limits for itself |
| `RUN_WORKER` | on | `false` leaves the background jobs to `cmd/worker`. Without either, no email is sent |
| `APP_URL` | `http://localhost:5173` | where links in emails lead. With `https` the cookie becomes `Secure` |
| `REALTIME_URL` | `ws://localhost:8081/rt` | where the app opens its WebSocket; `wss` in production |
| `TRUST_PROXY` | off | `true` behind our own proxy: rate limits then use `X-Forwarded-For` |
| `SMTP_ADDR`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | emails go to the log | the email service, over STARTTLS (port 587) |

## Change it

- **Tests:** `go test ./...`. Those that need a database run only with `TEST_DATABASE_URL`, and those with leaderboards, race tickets or shared rate limits only with `TEST_REDIS_URL` too (`redis://localhost:6379`). Each test makes and drops a database of its own and deletes its own Redis keys, so the development ones are safe to use.
- **After changing `api/openapi.yaml`:** `pnpm --filter @myx/shell generate` writes the TypeScript types.
- **After changing a query or a migration:** `pnpm --filter @myx/core generate` writes the Go code for the queries (sqlc, needs Docker).
- **Migrations** run before a new version starts, and going back a version doesn't undo them. So each one has to leave the version before it working.

## One module, three programs

| | Runs |
|---|---|
| `cmd/api` | the HTTP API for every MyX app, and the background jobs unless told not to |
| `cmd/worker` | only the background jobs |
| `cmd/realtime` | the live races: a WebSocket for each player, and the rooms, in its memory |

They share the code in `internal/`, so the Go port of typing-core exists once. Live races are a program of their own because they live differently: long connections and rooms in memory, where the API answers short requests. One realtime server holds all rooms.

The Docker image contains all three, and the migrations with the tool that runs them.

```
cmd/                   the three programs
internal/app/          puts the modules together, the same way for each program
internal/platform/     what every module uses: config, HTTP rules, email, rate limits
                       (Redis), jobs (River), and helpers for tests
internal/identity/     accounts, passwords, sessions, emailed links
internal/profile/      settings that follow the user
internal/typing/       runs: upload, history, bests, tickets, recordings
  ingest/              the checks on an upload
  recording/, metrics/ the Go port of typing-core: typing a run again, and its numbers
  text/                random words, quotes and stories
  jsstr/               strings as JavaScript counts them (UTF-16)
internal/leaderboard/  the boards: entries in Postgres, their order in Redis
internal/competition/  live races: the tickets into a room, and races that are over
  room/                one race room, an actor: one goroutine owns it
  live/                which rooms are open, and the players' connections
migrations/            SQL for goose
api/openapi.yaml       the contract with the apps
```

**Rules between modules**

- Each module has its own Postgres schema, and no module writes SQL against another's. The one exception is in migrations: a table with user data refers to `identity.users` with `ON DELETE CASCADE`, so deleting an account deletes all its data.
- Modules call each other only through Go interfaces.
- Queries are written for sqlc, next to their module, and always have parameters. No SQL is built from strings.

## What is stored where

| Schema | Tables |
|---|---|
| `identity` | `users`, `auth_sessions`, `email_tokens` |
| `profile` | `preferences` |
| `typing` | `sessions`, `session_raw`, `personal_bests`, `daily_progress`, `run_tickets`, `settings` |
| `leaderboard` | `entries` |
| `competition` | `races`, `race_participants` |
| `platform` | River's tables: the jobs |

- **Raw records are kept apart.** `typing.sessions` has one narrow row per run, and the gzipped record is in `typing.session_raw`, so a list never loads it. A minute of typing is 6 to 12 KB.
- **The history is read by position**, not by page number: "ten runs before this one". So pages stay right while new runs arrive on top.
- **Bests and daily totals are stored**, not computed from all runs each time.
- **Redis** never has the only copy of anything that matters. It holds rate limits, the order of the leaderboards, and the tickets into live races, which are over within a minute.
- **Rooms** of live races exist only in the realtime server's memory.

## Safety

- **Passwords** are hashed with argon2id, and only a few at a time, or sign-ins could use up the server's memory. An unknown email and a wrong password get the same answer after the same time.
- **Sessions and emailed links** are random tokens. The database only has their hashes, so a stolen table signs nobody in. A reset ends all sessions.
- **The cookie** is `HttpOnly`, `Secure` and `SameSite=Lax`, and every request that changes something needs a header that other sites can't send.
- **The username** is the only name others see: 3 to 20 letters, digits or underscores, unique whatever the case. Words that look official are taken (`internal/identity/username.go`). **The name** is optional and never leaves its owner's account: other modules can only ask for usernames.
- **Rate limits** count per address, per account and per inbox. Too many wrong passwords block an account for longer and longer, up to 15 minutes.
- **Ticket into a live race:** a random string that counts once, within a minute, and opens nothing but that room.
- **Uploads** have limits for bytes, keys and characters, and unknown fields are refused. What is checked after that is in [DATA_FLOW.md](../../docs/DATA_FLOW.md#43-what-the-server-checks).

When something new about users is stored, or shown to others, the [privacy page](../../apps/myxtype/privacy/index.html) has to say so.

## The same numbers on both sides

`packages/typing-core/test/fixtures/*.session.json` are recorded runs with their expected `*.summary.json`. `internal/typing` has to compute every summary exactly, and typing each run again has to give the same text, counters and mistakes. When the numbers change on purpose, the fixtures and both sides change in the same commit.

The details under "More" exist only here. Their expected values are in `internal/typing/metrics/testdata`: after an intended change, run `go test ./internal/typing/metrics -update` and read the diff.
