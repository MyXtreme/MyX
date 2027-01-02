<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/logo/myx-dark.svg">
  <img src="brand/logo/myx.svg" alt="MyX" width="220">
</picture>

**From my ex to my x.**

![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?logo=react&logoColor=61DAFB)
![Redux Toolkit](https://img.shields.io/badge/Redux_Toolkit-764ABC?logo=redux&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white)
![Vitest](https://img.shields.io/badge/Vitest-6E9F18?logo=vitest&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white)
![pnpm](https://img.shields.io/badge/pnpm-F69220?logo=pnpm&logoColor=white)
![Turborepo](https://img.shields.io/badge/Turborepo-EF4444?logo=turborepo&logoColor=white)

</div>

## About

MyX is a family of apps for training everyday skills: typing, reading and memory. Each skill gets its own app, and all of them share one design and one codebase.

| App          | Skill   | Status         |
| ------------ | ------- | -------------- |
| **MyXtype**  | Typing  | [Beta](https://myxtype.vercel.app) |
| **MyXread**  | Reading | Planned        |
| **MyXevoke** | Memory  | Planned        |

MyXtype is a typing test that shows where you lost speed and which mistakes you made, along with your final score. You can also race up to four others live, by link or in a quick match. With an account, your runs are verified and saved, and your settings follow you between devices.

**[Try MyXtype](https://myxtype.vercel.app)** (best on a computer with a real keyboard; phones and tablets work too).

## Getting started

You need [Node.js](https://nodejs.org) 22+ and [pnpm](https://pnpm.io) 10.

```sh
git clone https://github.com/MyXtreme/MyX.git
cd MyX
pnpm install
pnpm dev
```

Open http://localhost:5173 and start typing.

1. Pick a length: 15, 30 or 60 seconds, 25, 50 or 100 words, or one of your own in the settings. You can add punctuation, numbers and uppercase.
2. Type the text. The test starts on your first letter.
3. Read the result. **WPM** opens the speed graph, and **ACC** opens the text with your mistakes marked and a replay.
4. Retry the same text or go to the next one.

### Running the API

The app runs without the API; accounts, synced settings, the run history, and ranked or live races need it. To run it, you also need [Go](https://go.dev) 1.27+, [Docker](https://www.docker.com) and [goose](https://github.com/pressly/goose).

```sh
docker compose -f deploy/docker-compose.yml up -d   # PostgreSQL and Redis
cd services/core
goose -dir migrations postgres "postgres://myxtreme:1234@localhost:5432/myx" up
go run ./cmd/api                                    # http://localhost:8080/healthz
go run ./cmd/realtime                               # live races, in another terminal
```

Set `PORT` or `DATABASE_URL` to change the defaults.

### Checking your changes

```sh
pnpm check   # typecheck, lint, test and build (needs Go)
```

## How it works

1. **Record.** While you type, the app records every key press and its timing as a session.
2. **Analyse.** `typing-core` turns the session into a summary (speed, accuracy, consistency, pauses), the graph and the replay, all in the browser.
3. **Verify.** If you are signed in, the finished run is uploaded. The Go service replays every key and recalculates the summary itself, so saved results can be trusted. Both versions of the calculation are tested against the same sample sessions.
4. **Save.** The run goes into your history with your personal best for each mode. A run finished offline waits in the browser and is sent later.

## Project structure

```
apps/
  myxtype/        the typing app
packages/
  typing-core/    session recording, metrics and analysis (no React)
  shell/          shared frame: navigation, settings, themes, store setup
  ui/             shared components and design tokens
  hooks/          shared React hooks
  input/          keyboard input
  utils/          small pure helpers
services/
  core/           Go API and live races
deploy/           Docker Compose for local development, and the production server
tooling/          shared TypeScript and ESLint configs
brand/            logos, icons and Iks the cuttlefish
docs/             design documents
```

## Documentation

- [Project vision](docs/Project_Vision.md): what MyX is for and where it is going
- [Development rules](docs/CLAUDE.md): architecture and code conventions
- [Backend](docs/BACKEND.md): server design, database and roadmap
- [Data flow](docs/DATA_FLOW.md): how data moves between the app and the API
