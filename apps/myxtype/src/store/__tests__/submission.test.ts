// @vitest-environment jsdom
/**
 * Finished runs on their way to the server: which are sent, what waits in the
 * outbox, and when a waiting one is sent again.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { memoryPreferences, myxApi } from "@myx/shell";
import type { FinishedSession } from "@myx/typing-core";
import { stubApi } from "../../app/__tests__/fakeApi";
import { finishedSession, storedRun } from "../../app/__tests__/fakeRuns";
import { sessionFinished } from "../../features/session/state/sessionSlice";
import { pendingSessions } from "../../features/submission/pendingSessions";
import type { SessionUpload } from "../api";
import { makeStore } from "../store";

const idsOf = (uploads: readonly SessionUpload[]) =>
  uploads.map(({ session }) => session.header.id);

type Failure = { status: number; code: string } | "away";

/** A server that stores runs, or fails as told. */
function fakeServer(user: string | null = "iks") {
  const server = {
    user,
    /** Fails a run's upload; null means it is stored. */
    failure: (() => null) as (id: string) => Failure | null,
    /** Every upload that reached the server, in order. */
    uploads: [] as string[],
  };
  const requests = stubApi(({ method, path, body }) => {
    if (path === "/me") {
      return server.user === null
        ? { status: 401 }
        : { status: 200, body: { id: server.user } };
    }
    if (path === "/me/preferences") return { status: 200, body: { entries: {} } };
    if (method !== "POST") return { status: 200, body: { items: [], next: null } };
    const session = body.session as FinishedSession;
    const failure = server.failure(session.header.id);
    if (failure === "away") throw new TypeError("network down");
    server.uploads.push(session.header.id);
    return failure
      ? { status: failure.status, body: { code: failure.code, message: "" } }
      : { status: 201, body: storedRun(session) };
  });
  return Object.assign(server, { requests });
}

/** Opens the page: a store that has asked who is signed in. */
async function openPage() {
  const store = makeStore(memoryPreferences());
  await store.dispatch(myxApi.endpoints.getMe.initiate());
  return store;
}

const waiting = (user = "iks") => idsOf(pendingSessions.of(user));

beforeEach(() => localStorage.clear());
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("submitting a run", () => {
  it("sends the whole record and forgets it once stored", async () => {
    const server = fakeServer();
    const store = await openPage();
    const session = finishedSession("a");
    store.dispatch(sessionFinished(session));
    expect(waiting()).toEqual(["a"]); // before any answer

    await vi.waitFor(() => expect(waiting()).toEqual([]));
    const upload = server.requests.find(({ method }) => method === "POST");
    expect(upload).toMatchObject({
      path: "/typing/sessions",
      body: { session },
      csrf: "1",
    });
    expect(server.uploads).toEqual(["a"]);
  });

  it("keeps runs local when signed out or not worth storing", async () => {
    const server = fakeServer(null);
    (await openPage()).dispatch(sessionFinished(finishedSession("a")));
    expect(localStorage).toHaveLength(0);

    server.user = "iks";
    const tooShort = finishedSession("b");
    tooShort.header.startTimestamp = tooShort.header.endTimestamp - 100;
    (await openPage()).dispatch(sessionFinished(tooShort));
    expect(localStorage).toHaveLength(0);
    expect(server.uploads).toEqual([]);
  });

  it("sends a run typed offline when the browser is back online", async () => {
    const server = fakeServer();
    const store = await openPage();
    server.failure = () => "away";
    store.dispatch(sessionFinished(finishedSession("a", 1_000_000)));
    store.dispatch(sessionFinished(finishedSession("b", 2_000_000)));
    await vi.waitFor(() =>
      expect(
        server.requests.filter(({ method }) => method === "POST"),
      ).toHaveLength(2),
    );
    expect(waiting()).toEqual(["a", "b"]);

    server.failure = () => null;
    store.dispatch(myxApi.internalActions.onOnline());
    await vi.waitFor(() => expect(waiting()).toEqual([]));
    expect(server.uploads).toEqual(["a", "b"]); // each once, oldest first
  });

  it("sends what an earlier visit left, but only the user's own", async () => {
    const server = fakeServer();
    pendingSessions.add({ userId: "iks", session: finishedSession("a") });
    pendingSessions.add({ userId: "ada", session: finishedSession("b") });
    await openPage();
    await vi.waitFor(() => expect(waiting()).toEqual([]));
    expect(server.uploads).toEqual(["a"]);
    expect(waiting("ada")).toEqual(["b"]);
  });

  it("sends waiting runs after a new one got through", async () => {
    const server = fakeServer();
    const store = await openPage();
    pendingSessions.add({ userId: "iks", session: finishedSession("a") });
    store.dispatch(sessionFinished(finishedSession("b", Date.now())));
    await vi.waitFor(() => expect(waiting()).toEqual([]));
    expect(server.uploads).toEqual(["b", "a"]);
  });

  it("drops a refused run and never sends it again", async () => {
    const server = fakeServer();
    server.failure = () => ({ status: 422, code: "inconsistent-session" });
    const store = await openPage();
    store.dispatch(sessionFinished(finishedSession("a")));
    await vi.waitFor(() => expect(waiting()).toEqual([]));
    store.dispatch(myxApi.internalActions.onOnline());
    expect(server.uploads).toEqual(["a"]);
  });

  it("keeps a run the server can't take yet, without holding up the others", async () => {
    const server = fakeServer();
    server.failure = (id) =>
      ({
        a: { status: 500, code: "internal" },
        b: { status: 422, code: "update-client" },
      })[id] ?? null;
    for (const [i, id] of ["a", "b", "c"].entries()) {
      pendingSessions.add({ userId: "iks", session: finishedSession(id, i + 1) });
    }
    await openPage();
    await vi.waitFor(() => expect(server.uploads).toEqual(["a", "b", "c"]));
    await vi.waitFor(() => expect(waiting()).toEqual(["a", "b"]));
  });

  it("stops at the first sign that the rest would fail too", async () => {
    const server = fakeServer();
    server.failure = () => ({ status: 429, code: "rate-limited" });
    for (const id of ["a", "b"]) {
      pendingSessions.add({ userId: "iks", session: finishedSession(id) });
    }
    await openPage();
    await vi.waitFor(() => expect(server.uploads).toHaveLength(1));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(server.uploads).toHaveLength(1);
    expect(waiting()).toHaveLength(2);
  });

  it("reports numbers that differ from the server's", async () => {
    const report = vi.spyOn(console, "error").mockImplementation(() => {});
    fakeServer();
    const store = await openPage();
    store.dispatch(sessionFinished(finishedSession("a")));
    await vi.waitFor(() => expect(waiting()).toEqual([]));
    expect(report).not.toHaveBeenCalled();

    stubApi(({ body }) => {
      const run = storedRun(body.session as FinishedSession);
      run.metrics.summary.wpm += 1e-9;
      return { status: 201, body: run };
    });
    store.dispatch(sessionFinished(finishedSession("b")));
    await vi.waitFor(() => expect(report).toHaveBeenCalledOnce());
    expect(report.mock.calls[0][1]).toMatchObject({ id: "b", different: ["wpm"] });
  });
});

describe("the outbox", () => {
  it("keeps the newest 20 runs and clears what it can't read", () => {
    localStorage.setItem("myx:myxtype.pendingSession:broken", "{");
    localStorage.setItem("myx:shell.preferences", "{}");
    for (let i = 1; i <= 23; i++) {
      pendingSessions.add({ userId: "iks", session: finishedSession(`${i}`, i) });
    }
    const kept = waiting();
    expect(kept).toHaveLength(20);
    expect([kept[0], kept.at(-1)]).toEqual(["4", "23"]);
    expect(localStorage).toHaveLength(21); // and the other key is untouched
  });

  it("survives storage that refuses to save", () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("full", "QuotaExceededError");
    });
    pendingSessions.add({ userId: "iks", session: finishedSession("a") });
    expect(waiting()).toEqual([]);
  });
});
