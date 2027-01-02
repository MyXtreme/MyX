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
![Redis](https://img.shields.io/badge/Redis-FF4438?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white)
![pnpm](https://img.shields.io/badge/pnpm-F69220?logo=pnpm&logoColor=white)
![Turborepo](https://img.shields.io/badge/Turborepo-EF4444?logo=turborepo&logoColor=white)

</div>

MyX is a family of apps for training everyday skills. Each skill gets its own app, and all of them share one design, one account and one codebase.

| App          | Skill   | Status         |
| ------------ | ------- | -------------- |
| **MyXtype**  | Typing  | [Beta](https://myxtype.vercel.app) |
| **MyXread**  | Reading | Planned        |
| **MyXevoke** | Memory  | Planned        |

## MyXtype

A typing test that shows where you lost speed and which mistakes you made. **[Try it](https://myxtype.vercel.app)**: you don't need an account. It is best with a real keyboard, but phones and tablets work too.

![A live race between five players: a line for each of them on top, and everybody's caret in the text](docs/images/live-race.png)

- **Tests of any length.** 15, 30 or 60 seconds, 25, 50 or 100 words, or a length of your own. Add punctuation, numbers and capitals if you like.
- **Results you can look into.** Your speed over time, your rhythm, every mistake in the text and by type, and a replay of the whole run.
- **Live races.** Send a link to your friends, or meet whoever is there in a quick match. Up to five people race on random words or on quotes from old books. If nobody is there, you race recordings of others.
- **Ranked runs.** The server chooses the text and checks the run. There are leaderboards for the day, the week and all time.
- **An account, if you want one.** It keeps your runs, your bests and your settings. The [privacy page](apps/myxtype/privacy/index.html) says what is stored and who can see it.

![The result of a test: speed, accuracy, the typed text with its mistakes, and the replay](docs/images/result-mistakes.png)

## Run it yourself

You need [Node.js](https://nodejs.org) 22+ and [pnpm](https://pnpm.io) 10.

```sh
git clone https://github.com/MyXtreme/MyX.git
cd MyX
pnpm install
pnpm dev
```

Open http://localhost:5173 and start typing. Tests and results work without a server.

### With accounts and races

For accounts, history, leaderboards and live races you also need [Go](https://go.dev) 1.27+, [Docker](https://www.docker.com) and [goose](https://github.com/pressly/goose):

```sh
docker compose -f deploy/docker-compose.yml up -d   # PostgreSQL and Redis
cd services/core
goose -dir migrations postgres "postgres://myxtreme:1234@localhost:5432/myx" up
go run ./cmd/api                                    # accounts, runs, leaderboards
go run ./cmd/realtime                               # live races, in another terminal
```

### Check your changes

```sh
pnpm check   # types, lint, tests and build (needs Go)
```

## How it works

1. **Record.** While you type, the browser records every key and its time.
2. **Analyse.** From that record it computes your speed, the graph, the mistakes and the replay, right when you finish.
3. **Check.** If you are signed in, the record goes to the server. The server types your keys again and computes your speed itself, so nobody can simply send in a good result. Both sides are tested against the same recorded runs.
4. **Keep.** The run is in your history, and maybe on a leaderboard. One that was typed offline waits in the browser and is sent later.
5. **Race.** In a live race your keys go to the server while you type. It tells everybody how far you are, and decides who was fastest.

[How the data flows](docs/DATA_FLOW.md) explains each step, and where to find it in the code.

## What is where

```
apps/
  myxtype/        the typing app
packages/
  typing-core/    recording a run, its numbers and its analysis (no React)
  shell/          the frame of every app: navigation, settings, accounts, themes
  ui/             shared components and design tokens
  hooks/          shared React hooks
  input/          keyboard input
  utils/          small helpers
services/
  core/           the backend in Go: API, background jobs, live races
deploy/           databases for development, and the production server
docs/             how the data flows, and the rules for the code
brand/            logos, icons, and Iks the cuttlefish
tooling/          shared TypeScript and ESLint settings
```

## Read more

- [How the data flows](docs/DATA_FLOW.md), from a key press to the server and back
- [The backend](services/core/README.md): running it, its parts, what it stores
- [The production server](deploy/production/README.md): setting it up, deploys, backups
- [Rules for the code](docs/CLAUDE.md)
- [The brand](brand/README.md)

## Contact

Questions, ideas or a bug: [contact.myxapp@gmail.com](mailto:contact.myxapp@gmail.com)
