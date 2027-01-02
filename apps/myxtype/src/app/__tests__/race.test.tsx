// @vitest-environment jsdom
/**
 * Races through the real app, against a fake server: the passage comes with a
 * ticket, the ticket goes back with the run, and the leaderboard shows it.
 */
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { Provider } from "react-redux";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { memoryPreferences, myxApi } from "@myx/shell";
import type { FinishedSession } from "@myx/typing-core";
import App from "../App";
import {
  customLengthChanged,
  durationChosen,
  wordRangeChosen,
} from "../../features/session/preferences/typingPrefsSlice";
import { activityChanged } from "../../features/session/state/sessionSlice";
import { extendText } from "../../features/session/state/textThunks";
import type { Leaderboard } from "../../store/api";
import { makeStore } from "../../store/store";
import { stubApi, type FakeRequest } from "./fakeApi";
import { storedRun } from "./fakeRuns";

const USER = {
  id: "1",
  username: "Iks",
  name: "",
  email: "iks@myx.example",
  emailVerified: true,
};
const FLOW_TIMEOUT_MS = 30_000;

beforeEach(() => {
  localStorage.clear();
  window.matchMedia ??= ((query: string) => ({
    matches: false,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
  })) as unknown as typeof window.matchMedia;
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.setAttribute("open", "");
  };
  HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
    this.removeAttribute("open");
  };
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const numbered = (count: number) =>
  Array.from({ length: count }, (_, i) => `w${i}`).join(" ");

function fakeServer() {
  const server = {
    user: USER as typeof USER | null,
    tickets: true,
    board: { entries: [], you: null, players: 0 } as Leaderboard,
    issued: [] as FakeRequest["body"][],
    uploads: [] as FakeRequest["body"][],
    boardQueries: [] as string[],
    startWithinSeconds: 600,
  };
  stubApi(({ path, query, body, method }) => {
    if (path === "/auth/sign-out") {
      server.user = null;
      return { status: 204 };
    }
    if (!server.user) return { status: 401 };
    if (path === "/me") return { status: 200, body: server.user };
    if (path === "/me/preferences") return { status: 200, body: { entries: {} } };
    if (path === "/typing/tickets") {
      if (!server.tickets) return { status: 500 };
      server.issued.push(body);
      const words = body.completeOn === "timeEnd" ? 150 : Number(body.amount);
      return {
        status: 201,
        body: {
          id: `ticket-${server.issued.length}`,
          text: numbered(words),
          startWithinSeconds: server.startWithinSeconds,
        },
      };
    }
    if (path === "/typing/leaderboard") {
      server.boardQueries.push(query.toString());
      return { status: 200, body: server.board };
    }
    if (method === "POST") {
      server.uploads.push(body);
      const run = storedRun(body.session as FinishedSession);
      run.mode.activity = "compete";
      if (!body.ticket) run.verdict = "flagged";
      return { status: 201, body: run };
    }
    return { status: 200, body: { items: [], next: null } };
  });
  return server;
}

/** The app on the Race activity. */
async function openRace(account = USER.username) {
  const store = makeStore(memoryPreferences());
  render(
    <Provider store={store}>
      <App />
    </Provider>,
  );
  await screen.findByTitle(account);
  act(() => void store.dispatch(wordRangeChosen(25)));
  fireEvent.click(screen.getByRole("button", { name: "Activity: Measure" }));
  fireEvent.click(screen.getByRole("button", { name: "Race" }));
  return store;
}

type Store = Awaited<ReturnType<typeof openRace>>;
const sessionOf = (store: Store) => store.getState().session;
const textOf = (store: Store) => sessionOf(store).session.body.text;
const press = (key: string) =>
  act(() => void window.dispatchEvent(new KeyboardEvent("keydown", { key })));

describe("a race", { timeout: FLOW_TIMEOUT_MS }, () => {
  it("is typed with the server's passage and sent with its ticket", async () => {
    const server = fakeServer();
    const store = await openRace();
    // Nothing to type until the passage is here.
    expect(textOf(store)).toBeNull();
    press("w");
    expect(sessionOf(store).status).toBe("idle");

    await screen.findByText("Ranked");
    expect(server.issued).toEqual([
      {
        completeOn: "textEnd",
        amount: 25,
        difficulty: { punctuation: false, numbers: false, uppercase: false },
      },
    ]);
    expect(textOf(store)).toBe(numbered(25));

    // Real time: the record has to be long enough to be worth sending.
    for (const key of numbered(25)) {
      press(key);
      await new Promise((resolve) => setTimeout(resolve, 12));
    }
    expect(sessionOf(store).status).toBe("finished");
    await screen.findAllByText("ranked");
    expect(server.uploads).toHaveLength(1);
    expect(server.uploads[0]).toMatchObject({
      ticket: "ticket-1",
      session: { header: { activity: "compete" }, body: { text: numbered(25) } },
    });

    // The passage counted; only another one is on offer.
    expect(screen.queryByRole("button", { name: /same text again/ })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Next test" }));
    await screen.findByText("Ranked");
    expect(sessionOf(store).ticket?.id).toBe("ticket-2");
  });

  it("gets a new ticket for other settings, the duration included", async () => {
    const server = fakeServer();
    const store = await openRace();
    await screen.findByText("Ranked");
    act(() => void store.dispatch(durationChosen(15)));
    act(() => void store.dispatch(durationChosen(30))); // before the answer
    await screen.findByText("Ranked");
    await vi.waitFor(() => expect(server.issued).toHaveLength(3));
    await vi.waitFor(() => expect(sessionOf(store).ticket?.id).toBe("ticket-3"));
    expect(server.issued.at(-1)).toMatchObject({ completeOn: "timeEnd", amount: 30 });

    act(() => void store.dispatch(activityChanged("measure")));
    expect(sessionOf(store).ticket).toBeNull();
    expect(textOf(store)).not.toContain("w1 ");
  });

  it("shows a timed passage in parts, and only words of the ticket", async () => {
    fakeServer();
    const store = await openRace();
    act(() => void store.dispatch(durationChosen(15)));
    await vi.waitFor(() => expect(sessionOf(store).ticket?.id).toBe("ticket-2"));
    const whole = numbered(150);
    expect(textOf(store)).toBe(`${numbered(60)} `);
    act(() => void store.dispatch(extendText()));
    expect(textOf(store)).toBe(`${numbered(120)} `);
    act(() => void store.dispatch(extendText()));
    expect(textOf(store)).toBe(whole);
    act(() => void store.dispatch(extendText()));
    expect(textOf(store)).toBe(whole);
  });

  it("has no leaderboard for a length of the user's own", async () => {
    const server = fakeServer();
    const store = await openRace();
    await screen.findByText("Ranked");
    act(() => void store.dispatch(customLengthChanged({ of: "wordRange", length: 40 })));
    await screen.findByText("This length has no leaderboard.");
    // The server still makes the passage, so the run can be verified.
    expect(server.issued.at(-1)).toMatchObject({ completeOn: "textEnd", amount: 40 });
    expect(textOf(store)?.split(" ")).toHaveLength(40);

    const queries = server.boardQueries.length;
    fireEvent.click(screen.getByRole("button", { name: "Leaderboard" }));
    const dialog = await screen.findByRole("dialog", { name: "Leaderboard" });
    await within(dialog).findByText("This length has no leaderboard.");
    expect(server.boardQueries).toHaveLength(queries);
  });

  it("can be typed without a ticket, but says that it won't rank", async () => {
    const server = fakeServer();
    server.tickets = false;
    const store = await openRace();
    await screen.findByText(/can't reach the server/);
    expect(textOf(store)?.split(" ")).toHaveLength(25);

    server.tickets = true;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByText("Ranked");
    expect(sessionOf(store).ticket?.id).toBe("ticket-1");
  });

  it("asks a signed-out user to sign in, and ranks once they have", async () => {
    const server = fakeServer();
    server.user = null;
    const store = await openRace("Sign in");
    fireEvent.click(await screen.findByRole("button", { name: "Sign in to race" }));
    await screen.findByRole("dialog", { name: "Sign in" });
    expect(server.issued).toEqual([]);

    server.user = USER;
    await act(async () => void store.dispatch(myxApi.util.invalidateTags(["User"])));
    await vi.waitFor(() => expect(sessionOf(store).ticket?.id).toBe("ticket-1"));

    await act(() => store.dispatch(myxApi.endpoints.signOut.initiate()));
    await screen.findByRole("button", { name: "Sign in to race" });
    expect(sessionOf(store).ticket).toBeNull();
  });

  it("swaps a passage that has waited too long", async () => {
    const server = fakeServer();
    server.startWithinSeconds = 0.05;
    const store = await openRace();
    await vi.waitFor(() => expect(server.issued.length).toBeGreaterThan(1));
    // The last short one is swapped too; its successor stays.
    const short = server.issued.length;
    server.startWithinSeconds = 600;
    await vi.waitFor(() =>
      expect(sessionOf(store).ticket?.id).toBe(`ticket-${short + 1}`),
    );
  });
});

describe("the leaderboard", () => {
  const entry = (rank: number, username: string) => ({
    rank,
    username,
    wpm: 100 - rank / 100,
    accuracy: 97.6,
  });

  it("shows the chosen test's board, and the user below it", async () => {
    const server = fakeServer();
    server.board = {
      entries: [entry(1, "Ada"), entry(2, "Bob")],
      you: entry(73, "Iks"),
      players: 80,
    };
    const store = await openRace();
    await screen.findByText("Ranked");
    fireEvent.click(screen.getByRole("button", { name: "Leaderboard" }));
    const dialog = await screen.findByRole("dialog", { name: "Leaderboard" });
    await within(dialog).findByText("Ada");
    const rows = () =>
      within(dialog)
        .getAllByRole("row")
        .slice(1)
        .map((row) => row.textContent);
    expect(rows()).toEqual(["1Ada99.9998%", "2Bob99.9898%", "73Iks you99.2798%"]);
    expect(within(dialog).getByText("25 words")).toBeTruthy();
    expect(server.boardQueries).toEqual([
      "completeOn=textEnd&amount=25&period=day&punctuation=false&numbers=false&uppercase=false",
    ]);

    // Typing belongs to the overlay now.
    press("w");
    expect(sessionOf(store).status).toBe("idle");

    server.board = {
      entries: [entry(1, "Iks")],
      you: entry(1, "Iks"),
      players: 1,
    };
    fireEvent.click(within(dialog).getByRole("button", { name: "All time" }));
    await vi.waitFor(() => expect(rows()).toEqual(["1Iks you99.9998%"]));
    expect(server.boardQueries.at(-1)).toContain("period=all");
  });

  it("says so when nobody has raced", async () => {
    fakeServer();
    await openRace();
    fireEvent.click(screen.getByRole("button", { name: "Leaderboard" }));
    await screen.findByText("Nobody has raced here yet.");
  });
});
