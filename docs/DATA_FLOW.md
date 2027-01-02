# MyXtype data flow

How data moves through MyXtype: from a key press to the screen, to the server and back. This describes the code as it is. How the backend itself is built is in [services/core/README.md](../services/core/README.md).

| Short here | Full path |
|---|---|
| `app/` | `apps/myxtype/src/` |
| `core/` | `packages/typing-core/src/` |
| `shell/` | `packages/shell/src/` |
| `server/` | `services/core/internal/` |

1. [The big picture](#1-the-big-picture)
2. [Where data lives in the browser](#2-where-data-lives-in-the-browser)
3. [From the first key to the result](#3-from-the-first-key-to-the-result)
4. [Upload](#4-upload)
5. [Ranked runs and leaderboards](#5-ranked-runs-and-leaderboards)
6. [Live races](#6-live-races)
7. [Settings](#7-settings)
8. [Accounts](#8-accounts)
9. [Background jobs](#9-background-jobs)
10. [The API](#10-the-api)
11. [When something goes wrong](#11-when-something-goes-wrong)
12. [Where to find it](#12-where-to-find-it)

---

## 1. The big picture

```
┌─ Browser: apps/myxtype + packages/* ─────────────────────────────────────────┐
│                                                                              │
│  keyboard ─► @myx/input ─► run engine ─► recorder       every key, no store  │
│                                │             │                               │
│                 started, over  ▼             ▼  the finished record          │
│           Redux store: session · typingPrefs · raceRoom · resultView · …     │
│                │ selectors                │ settings, runs to upload         │
│                ▼                          ▼                                  │
│           view hooks ─► React        localStorage                            │
└──────┬──────────────────────────────────────────────────┬────────────────────┘
       │ HTTPS /v1: the record of a run                   │ WebSocket /rt: the keys
       │ (what was typed, never how well)                 │ of a live race
┌──────▼────────────────────────────────┐  ┌──────────────▼────────────────────┐
│ API (cmd/api)                         │  │ Live races (cmd/realtime)         │
│ accounts · settings · runs · history  │  │ one goroutine per room: it types  │
│ leaderboards · background jobs        │  │ the keys again and tells everybody│
└──────┬────────────────────────────────┘  └──────────────┬────────────────────┘
       └───────► PostgreSQL: everything that stays ◄──────┘
                 Redis: rate limits, the order of leaderboards, race tickets
```

Three rules hold everywhere:

1. **The browser sends what was typed, never how well.** The server types the keys again and computes the numbers itself.
2. **The browser's numbers are for right now, the server's are the record.** History, bests and leaderboards only know the server's. Both sides run the same formulas, and the golden files in `packages/typing-core/test/fixtures` pin them, so the two never differ.
3. **What the browser checks is for the user, not for security.** Anything it checks can be bypassed, so the server checks it again.

| | Browser | Server |
|---|---|---|
| Drawing, animation, focus | everything | nothing |
| Keys: capture, meaning, recording | everything | types the log again to check it |
| The six main numbers (WPM, raw WPM, accuracy, consistency, paused, away) | at once, until the server answers | the ones that count |
| More details (strict and burst speed, error counts, pauses …) | shows them | the only place that computes them |
| Graph, mistakes, rhythm, replay | the only place that computes them | never |
| The text | random words, in tests of one's own | for ranked runs and live races |
| Settings | a copy, there at the first render | a copy that follows the account |
| Account, history, bests, leaderboards | shows them | owns them |

---

## 2. Where data lives in the browser

### 2.1 What changes with every key: not in the store

Through the store, every selector and middleware would run at typing speed. So this stays in hooks, refs and closures:

| Data | Lives in |
|---|---|
| The text typed so far | `useState` in `useRunEngine` |
| The record: clock, counters, key and mistake log, a snapshot every second, pauses | the recorder (`core/recording/createSessionRecorder.ts`), one per mounted test |
| Seconds on screen, and the end of a timed test | `useRunClock` |
| The caret | its element's style, set by `useCaretPosition` without a render |
| Lines scrolled, and the element of every character | `useAutoScroll` |
| The other players' carets, and one's own keys on their way to the room | `useRivalCarets`, `keyBatches.ts` |
| The replay's clock | `useReplayPlayer` |

### 2.2 What several features need: the store

| Slice | Holds | Kept after a reload |
|---|---|---|
| `session` | activity, status, the finished record, the ticket of its text, `attempt` | |
| `typingPrefs` | length, modifiers, the user's own lengths, look of the text, others' carets, restart key, graph lines | here and in the account |
| `typingDevice` | whether to offer the on-screen keyboard | only here |
| `raceRoom` | the live race room: the newest state from the server, and how far everybody is | |
| `resultView` | how the result card is looked at: graph or passage, hover, highlight, scroll | |
| `history` | which past run is open | |
| `leaderboard` | whether it is open, and its period | |
| `shell.preferences` | the theme | here and in the account |
| `shell.layout` | `focused` while typing, so that everything else fades | |
| `shell.settings`, `shell.account` | whether these overlays are open | |
| `myxApi` | RTK Query's cache of everything from the server | |

Slices don't know each other. What one change means for another slice is in one file, `app/store/listeners.ts` ([3.1](#31-the-life-of-a-run)).

The analysis of a finished run is not stored but derived: `selectSessionResults` computes it once per run and remembers it.

### 2.3 Data from the server

It lives only in the RTK Query cache and is never copied into a slice, so loading, errors and refetching come from one place. Two things are exceptions on purpose: settings, which the slices own ([7](#7-settings)), and the live race, which arrives over a WebSocket ([6](#6-live-races)).

### 2.4 Where does new data go?

Take the first "yes":

1. Does it change with every key or frame? → a hook, a ref or a closure.
2. Does it come from the server? → an RTK Query endpoint.
3. Can it be computed from what is there? → a selector.
4. Does another feature or a listener need it? → a slice.
5. Must it survive a reload? → a slice, listed under `persisted` or `deviceOnly` in `app/store/store.ts`, with a function that checks what storage returns.
6. Otherwise → the one view hook that uses it.

---

## 3. From the first key to the result

### 3.1 The life of a run

```
             the first letter                     time is up, or the last word is typed
 ┌──────┐     sessionStarted      ┌─────────┐      sessionFinished(record)     ┌──────────┐
 │ idle │ ──────────────────────► │ running │ ───────────────────────────────► │ finished │
 └──────┘                         └─────────┘                                  └──────────┘
    ▲  ▲        restart key            │                                            │
    │  └──────── sessionReset ─────────┘                                            │
    └─────────── sessionReset ({ keepText }): Retry = same text, Next = new ────────┘
```

A run that is dropped with the restart key is never recorded. That key (Tab, Enter or Esc) counts only during a run, so at any other time Tab still moves the focus. Every reset raises `session.attempt`, which is the React key of the test: the next one mounts with nothing typed.

What follows from a change (`app/store/listeners.ts`):

| When | Then |
|---|---|
| a run starts | the layout gets `focused`, and the navigation fades |
| a run ends or is reset | the layout is back, and the result card starts fresh |
| activity, length or modifiers change, or the account's settings arrive, and no run is on | a new text, if the old one no longer fits |
| the user signs in or out while a ranked run waits for its first key | a new text, with or without a ticket |
| a ticket has waited for 10 minutes | a new text with a new ticket |
| a past run is opened | its card takes the screen; an unfinished test is dropped |
| the user signs out | an open past run closes |
| a run ends, the user becomes known, or the browser is back online | runs are uploaded ([4.1](#41-the-outbox)) |

In a live race the room brings its own text, so the listeners leave the text alone there.

### 3.2 The text

`app/features/session/state/textThunks.ts` gets a text when there is none, or when the settings changed:

- **Measure:** `generateText` makes random words here in the browser: exactly as many as a word test needs, or a first part for a timed one.
- **Race:** the server sends the words, together with a ticket ([5](#5-ranked-runs-and-leaderboards)).
- **Live race:** the room sends random words or a quote ([6](#6-live-races)).

A timed test shows its text in parts. When only 40 characters are left, `extendText` adds more: new random words, or the next part of a ranked text.

Which lengths and modifiers there are is defined per activity in `app/features/activities/activities.ts`. Beside them stands a length of the user's own, from the settings: 5 to 600 seconds, or 5 to 500 words.

### 3.3 A key

```
window "keydown", or "input" in the hidden KeyField (on-screen keyboards)
  └─ useInputManager (@myx/input)           drops bare Shift, Ctrl and the like
      └─ onKey in useRunEngine              app/features/session/engine/useRunEngine.ts
          1. an overlay is open, or there is no text yet → not for us
          2. the restart key, in a test of one's own → drop the run
          3. routeKey: what kind of key is it?              core/recording/routeKey.ts
               with Ctrl, Alt or Meta, or no character → only counted
               the time is already up → finish
          4. resolveWordKey: what does it do to the text?   core/recording/wordInput.ts
               letter · extra letter · space · delete · nothing
          5. idle, and it is a letter → start the recorder, sessionStarted
          6. recorder.capture: log it, count it, note a mistake, say if it is blocked
          7. in a live race → also on its way to the room
          8. not blocked → setTypedText
          9. the last word is complete → finish
```

`useTypingEngine` (a test of one's own) and `useRaceEngine` (a live race) are thin layers around `useRunEngine`. They only differ in what starts a run and in what happens with its keys and its end.

**Drawing.** `useTextView` splits the text into words. Each word is a memoized component with plain values, so a key redraws the one or two words it changes, also in a text of 500 words. The caret moves by writing to its element; React doesn't render for it.

**The store** hears little of this. A run of a minute has about 400 keys and causes fewer than ten actions: started, a few times more text, typing or away, finished.

### 3.4 Time

Each run has one clock (`core/recording/sessionClock.ts`). All elapsed times come from `performance.now()`, which nobody can turn back; the time of day is only stored beside them.

| Timer | Does | Owner |
|---|---|---|
| every second | a snapshot of all counters | the recorder |
| 400 ms without a key | a pause begins; after 2 seconds it counts as away | the recorder |
| at each full second | the number on screen | `useRunClock` |
| when the time is up | ends a timed test | `useRunClock` |

### 3.5 The end

```
finish(reason)
  ├─ recorder.stop()                → the record (TypingSession)
  └─ sessionFinished(record)        → the store; the upload starts (4.1)
        └─ the test unmounts, and with it the recorder, timers and refs
           the result card mounts
             ├─ validateSession     can it be shown, and is it worth sending?
             └─ analyzeSession      the six numbers, graph, mistakes, rhythm, replay
```

The **record** (`core/model/session.ts`) holds everything that is known about a run, and is what gets uploaded:

- `header`: an id made in the browser, the version of the format, the activity, start and end, the settings at the start, and how the run ended.
- `body`: the text, what was typed, every key with its time (`keyEvent`), mistakes, pauses, and the counters at each second (`timeLine`).

### 3.6 The result card

The card shows one run in three ways: over time (graph), in the text (passage) and in small (map). They don't call each other. All read and write the `resultView` slice, so a mistake chosen in the sidebar lights up in the passage and on the map. A request such as "scroll there" carries a number that goes up each time, so the same request can be made twice.

`analyzeSession` computes all of it in the browser, and never looks at the text again for each key: the end of a ten-minute run must not freeze the screen.

### 3.7 Retry, next, past runs

- **Retry** keeps the text only if it still fits the settings, which can be changed on the result screen. A ranked text counts once, so after a race there is only Next.
- **A past run** is the same card. The server sends the stored record, and `analyzeSession` builds everything from it again (`app/features/history/usePastRun.ts`).

---

## 4. Upload

### 4.1 The outbox

```
sessionFinished
  └─ app/features/submission/submissionListeners.ts
       not worth storing, or not signed in → it stays here, and is gone with the next run
       else: 1. pendingSessions.add(run)        written down before anything is sent
             2. POST /v1/typing/sessions
                  stored    → out of the outbox; an open history reloads
                  refused   → out of the outbox; it would be refused again
                  otherwise → it stays, and is sent again later
```

Waiting runs are sent again when the user becomes known (page load, sign-in), when the browser is back online, and after another run got through. One at a time, the oldest first.

- **A listener sends, not a component.** The result card is gone as soon as somebody presses Next; the upload has to outlive it.
- **The id makes it safe.** It is made when typing starts. However often a run is sent, the server stores it once and gives the same answer.
- **The outbox** keeps the newest 20 runs in localStorage, one entry each, so that two tabs don't overwrite each other. Every run knows whose it is and is only ever sent for that user.
- **There is no slice for it.** `submissionOf` reads the state of an upload from RTK Query's cache.

### 4.2 What is sent

`{ session, ticket? }` as gzipped JSON: the record, and the ticket if there was one. Numbers such as WPM are not part of it, and the server refuses fields it doesn't know.

### 4.3 What the server checks

```
request ─► 1 the door ─► 2 shape ─► 3 structure ─► 4 fit ─► 5 replay ─► 6 by hand? ─┐
                         answer ◄─ 9 ◄─ 8 store ◄─ 7 numbers ◄──────────────────────┘
```

| | Checks | If not |
|---|---|---|
| 1 The door | signed in; 30 runs at once, then one every 2 seconds; at most 4 MB, counted after unpacking | 401, 429, 413 |
| 2 Shape | the format's version first, then strict JSON | 422 `update-client` or `invalid-session` |
| 3 Structure | every field is there; the end fits the settings; snapshots cover the whole run; at most 20,000 keys and 20,000 characters (`metrics/validate.go`) | 422 `invalid-session` |
| 4 Fit | the length is allowed; a word test has that many words, all typed; no key after the end (`ingest/integrity.go`) | 422 `invalid-session` |
| 5 Replay | typing the key log again gives exactly the same text, mistakes and counters at every second (`recording.Verify`) | 422 `inconsistent-session` |
| 6 By hand? | no faster than 350 WPM, no machine's rhythm, no pasted bursts, both clocks agree (`ingest/plausibility.go`) | stored, but `flagged` |
| 7 Numbers | computed from the log (`metrics/`) | |
| 8 Store | in one transaction: the ticket is used up, the run and its raw record are stored, the jobs are queued, the best is raised | 500, and the browser tries again |
| 9 Answer | the run with the server's numbers, its verdict, and whether it is a personal best | |

Steps 2 to 7 are in `server/typing/ingest` and the packages it calls.

- **Flagged, not refused.** Somebody honest may look odd once. Their run stays in the history as "not ranked", and the signs are stored to tune the limits. They are never sent to the browser.
- **Why step 5 matters.** Checking only the formulas would prove nothing: a script can make up numbers that fit together. To fake a log that survives the replay is as much work as typing.
- **Lengths** are allowed in two places, `ingest/integrity.go` and `TEST_LENGTHS` in typing-core. To allow more, deploy the server first: a refused run is not sent again.

What stops cheating, in one table:

| Somebody … | … but |
|---|---|
| sends made-up results | only the key log counts, and the server types it again |
| changes their own requests | the same: nothing in them is believed |
| lets a script type | rhythm, bursts and speed give most scripts away. One that imitates human gaps still gets through |
| sends a good run twice | each ranked text has a ticket that counts once |
| learns a ranked text by heart | its ticket is good for 10 minutes |
| turns back a clock | speeds use elapsed time, and tickets the server's clock |
| claims in a live race to be fast | the server times the keys when they arrive |

### 4.4 What the card shows

The local numbers are there at once. When the answer comes, the server's take their place, with a tag: verified, ranked, personal best, not ranked or not counted. Until then the tag says saving, waiting to upload, or reload to save. "More" shows the details only the server computes.

The numbers don't move when the server answers. If they ever do, that is a bug in one of the two sides, and the browser logs it as an error.

---

## 5. Ranked runs and leaderboards

In a test of one's own the browser makes the text, so the server can't know whether it was fair. A ranked run (the activity "Race") gets its text from the server:

```
Race is chosen, or its settings change
  └─ POST /v1/typing/tickets { length, modifiers } → { id, text, startWithinSeconds }
type it
  └─ POST /v1/typing/sessions { session, ticket: id }
       the server deletes the ticket as it reads it, in the transaction that stores the run
```

| The run doesn't rank | when |
|---|---|
| `no-ticket` | there is none, or it is unknown, used or somebody else's |
| `wrong-ticket` | length, modifiers or text are not those of the ticket |
| `late` | it came after the ticket's time: 10 minutes to start, the run itself, and 2 minutes for the way back |
| `too-soon` | it claims to be longer than the ticket has existed |

- **Without a ticket there is still a race.** Signed out, or if the server doesn't answer within 8 seconds, the browser makes the text, and the bar under it says that the run won't rank and what to do about it.
- **What ranks:** random words, in the lengths the app offers (15, 30 and 60 seconds; 25, 50 and 100 words). Every length with its modifiers has a board of its own for the day, the week and all time. A run of the user's own length has a personal best but no board, where they would be alone. A run on a quote has neither, because a text can be learned.

**How a board stays right** (`server/leaderboard`). Postgres keeps one entry per user, board and period. Redis keeps only the order, as a sorted set, because finding a rank there needs no scan. A run is written to Postgres first, by a job, and then to Redis. Both writes only ever raise a speed, so they may be repeated or come late. If Redis loses a board, whoever opens it next builds it again from Postgres.

---

## 6. Live races

Up to five players type the same text at the same time, signed in or as guests (`guest-4821`). The highest net WPM wins, timed from the shared start.

- **A private room** has a link (`#race=K7M2QX`). Whoever has been there longest is the host, chooses what is typed (a time, a number of words, or a quote of some length) and starts the races.
- **A quick match** is one race on a quote of 31 to 60 words, with whoever is there. It starts 10 seconds after the second player comes, or at once when it is full. Whoever is still alone after 20 seconds races recordings.

```
browser                              API                        realtime server
   │  POST /v1/typing/race-tickets    │                              │
   │ ───────────────────────────────► │  ticket → Redis, 1 minute    │
   │ ◄─────────────────────────────── │                              │
   │  WebSocket /rt: enter { ticket } │                              │
   │ ──────────────────────────────────────────────────────────────► │ reads and deletes it
   │ ◄────────────────────────────────────────────────────────────── │ welcome, state
   │  ping, pong: whose clock is how far off?                        │
   │ ◄── state: race, startAt (in 3 s), a run ticket ─────────────── │ tickets → Postgres
   │ ─── keys, every 60 ms ────────────────────────────────────────► │ types them again
   │ ◄── progress, 10 times a second ─────────────────────────────── │
   │ ◄── state: places ───────────────────────────────────────────── │ race → Postgres
   │  POST /v1/typing/sessions { record, run ticket }                │
   │ ───────────────────────────────► │  like every other run        │
```

**The room** (`server/competition/room`) is an actor: one goroutine owns everything about it and takes events from an inbox, so nothing needs a lock. It never waits for a player. Somebody whose connection can't keep up counts as dropped, and somebody who types nothing for 30 seconds is out.

**State, not changes.** Whenever something changes, everybody gets the whole state of the room. Whoever comes late or comes back needs nothing that was sent before. Only the progress comes separately.

**The server believes no speed.** It types the keys itself and sends out its own numbers. A key counts as typed at most one second before it arrived, whatever its time says; only after a lost connection it may be older. A run faster than 350 WPM gets no place.

**Lost connections.** The seat is kept for 10 seconds. The client comes back by itself with the token from its welcome, reads in the state which batch of keys arrived last, and sends the rest. Closing the tab counts as leaving. When the server restarts, races end. The players of a private room come back to it, and those of a quick match can look for another.

**The runs** of signed-in players go the usual way: each one records its own and uploads it with a ticket, which the realtime server made at the start. So a live race needs no second way into the history, and a run isn't lost when its connection was. The race itself is stored with the places; run and race find each other by the ticket. That is how the history knows "2nd of 4". Of guests nothing is stored.

**Recordings** are earlier runs of others on a quote, the ones nearest to one's own speed. The room types their keys again at the times they were typed. Users can keep their runs out of this in the settings.

In the browser, `raceConnection.ts` keeps the connection and knows nothing of the store, `roomThunks.ts` turns what it hears into actions, and `roomSlice.ts` holds the newest state. Messages and states are described in `services/core/api/openapi.yaml` (`RaceClientMessage`, `RaceServerMessage`).

---

## 7. Settings

The first render has to be right, so settings are read from localStorage while the store is built. The account's copies come later, as an action.

```
page load   localStorage ──► the store's first state
user known  GET /v1/me/preferences ─► (a run is on? wait for its end) ─► take, upload or keep each
            └─► preferencesHydrated: every slice checks and takes its own document
a change    reducer ─► localStorage
            └─► one second of quiet ─► PUT /v1/me/preferences
```

Every document (`shell.preferences`, `myxtype.typingPrefs`) has a mark beside it: whose copy it is, when it changed, and whether an upload is still open. From that, `reconcile` in `shell/state/preferenceSync.ts` decides:

| The account has a copy | The mark here | Then |
|---|---|---|
| no | any | upload, if something was ever chosen here |
| yes | nobody's, or another user's | take the account's |
| yes | this user's, with a newer change that was not uploaded | upload |
| yes | this user's, otherwise | take the account's |

- **At sign-in the account wins.** After sign-out the settings stay on the device but belong to nobody.
- **Between two browsers the newest change wins.** The server compares the times, so the order of arrival doesn't matter. A wrong clock can't win for ever: the server counts a time in the future as now.
- **Never during a run.** New settings wait for its end.

To add a document: list it under `persisted` in the app's store, handle `preferencesHydrated` in its slice, and add its key to `PreferenceKey` in `openapi.yaml` and to `server/profile/service.go`.

Two settings are different. The on-screen keyboard belongs to the device and is never synced. Whether others may race one's runs is decided on the server, so it is kept there (`GET`, `PUT /v1/typing/settings`).

---

## 8. Accounts

- The session is a random token in an `httpOnly` cookie, for 30 days. No script can read it, and the database only has its hash.
- Requests that change something need the header `X-MyX-CSRF`, which no other site can send.
- Others only ever see the **username**. The name is optional, and only its owner gets to see it.
- `getMe` answers `null` for somebody who is signed out: that is not an error.
- **Signing out** empties the whole API cache. Settings stay on the device. Waiting runs stay too, until the same user is back.
- **Deleting the account** needs the password. One deletion in the database takes everything with it, because every table refers to the user with `ON DELETE CASCADE`. The browser forgets the waiting runs and leaves a live race room. In a race that is on, the others keep their places.

What MyX stores about its users, in their words, is on the [privacy page](../apps/myxtype/privacy/index.html). Whoever changes what is stored changes that page too.

The account overlay and its API calls belong to the shell, because all MyX apps share them. Each app adds its own endpoints to the same API (`app/store/api.ts`).

---

## 9. Background jobs

Jobs are rows in Postgres, kept by River. One that follows from a change is added in the same transaction, so it exists exactly when the change does. A job can run twice, and each one is written to survive that. They run inside the API, or in `cmd/worker`.

| Job | When | Does |
|---|---|---|
| `leaderboard.run` | a run ranks | puts it on the boards of the day, the week and all time |
| `typing.recount_day` | a run was accepted | counts that user's day again (`typing.daily_progress`) |
| `identity.verification_email`, `identity.reset_email` | sign-up, or the user asks | makes the link and sends it |
| `typing.ticket_cleanup` | every hour | deletes tickets that are too old |
| `leaderboard.cleanup` | every day | deletes days and weeks that ended two weeks ago |

---

## 10. The API

`services/core/api/openapi.yaml` is the contract. The TypeScript types are generated from it: after a change, run `pnpm --filter @myx/shell generate`.

| | Does |
|---|---|
| `GET`, `PATCH /v1/me` | the signed-in user; change username and name |
| `POST /v1/me/delete` | delete the account; needs the password |
| `POST /v1/auth/sign-up`, `sign-in`, `sign-out` | accounts |
| `POST /v1/auth/verify-email`, `…/resend` | the emailed link, and a new one |
| `POST /v1/auth/password-reset`, `…/confirm` | ask for a link, and use it |
| `GET`, `PUT /v1/me/preferences` | the synced settings |
| `POST /v1/typing/sessions` | upload a run |
| `GET /v1/typing/sessions`, `…/{id}` | the history in pages of ten, and one run with its record |
| `POST /v1/typing/tickets` | a text for a ranked run |
| `GET /v1/typing/leaderboard` | the best 50 of a board, and the user's own place |
| `POST /v1/typing/race-tickets` | the way into a live race, also for guests |
| `GET`, `PUT /v1/typing/settings` | whether others may race the user's runs |
| `GET /rt` | the WebSocket of the live races, on the realtime server |

- An error is `{ code, message }`. The app shows its own text for each code; the message is for logs.
- Three versions change separately: `/v1` with the API, `recordVersion` with the format of a run, `schemaVersion` with the meaning of the numbers.

---

## 11. When something goes wrong

| | Then |
|---|---|
| Offline when a run ends | it waits in the outbox and is sent later |
| The tab is closed right after a run | the same: it was written down before it was sent |
| The tab is closed during a run | the run is lost, on purpose: unfinished runs have no result |
| The same run is sent twice | it is stored once |
| The server refuses a run | the tag says "not counted", and it is never sent again |
| The server is down or slow, or the user is signed out | the run waits |
| The app is older than the server | "reload to save"; the run waits for the new version |
| A live race loses its connection | it comes back by itself; typing goes on meanwhile |
| The realtime server restarts | the race ends; the players of a private room come back to it by themselves |
| Redis is down | no leaderboards and no live races; everything else works, and each server counts rate limits for itself |
| The computer's clock is wrong | speeds are right anyway; a time in the future counts as now |
| Browser storage is full or blocked | settings aren't kept, and a run is sent once, from memory |

---

## 12. Where to find it

**In the browser**

| | |
|---|---|
| The store, and what follows from what | `app/store/store.ts`, `listeners.ts` |
| A run | `app/features/session/engine/useRunEngine.ts`, `state/sessionSlice.ts`, `state/textThunks.ts` |
| Its text on screen | `app/features/session/text/useTextView.ts`, `TextView.tsx` |
| What a key means | `core/recording/routeKey.ts`, `wordInput.ts` |
| The record | `core/recording/createSessionRecorder.ts`, `core/model/session.ts` |
| The numbers | `core/metrics/summary.ts` |
| Graph, mistakes, rhythm, replay | `core/insights/analyzeSession.ts` |
| The result card | `app/features/results/` |
| Upload | `app/features/submission/` |
| History and past runs | `app/features/history/` |
| Ranked runs and leaderboards | `app/features/race/` |
| Live races | `app/features/race/room/` |
| Synced settings | `shell/state/preferenceSync.ts` |
| Accounts | `shell/account/`, `shell/api/myxApi.ts` |

**On the server**

| | |
|---|---|
| Runs: upload, history, tickets | `server/typing/` |
| The checks | `server/typing/ingest/`, `metrics/`, `recording/` |
| Quotes and stories | `server/typing/text/passages.json` |
| Leaderboards | `server/leaderboard/` |
| Live races | `server/competition/room/`, `server/competition/live/` |
| Accounts, settings | `server/identity/`, `server/profile/` |
