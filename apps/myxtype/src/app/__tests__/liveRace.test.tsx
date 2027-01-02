// @vitest-environment jsdom
/**
 * Live races through the real app, against a fake server and a fake socket: the
 * link opens the room, the room's text is typed by its clock, every key goes to
 * the room, and the run goes the way of every other run.
 */
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { Provider } from "react-redux";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { memoryPreferences, settingsOpened } from "@myx/shell";
import type { FinishedSession } from "@myx/typing-core";
import privacyPage from "../../../privacy/index.html?raw";
import App from "../App";
import type { RoomState } from "../../features/race/room/protocol";
import { leaveRoom } from "../../features/race/room/roomThunks";
import { makeStore } from "../../store/store";
import { stubApi, type FakeRequest } from "./fakeApi";
import { storedRun } from "./fakeRuns";
import { FakeSocket, raceOn, roomState, stubSocket } from "./fakeSocket";

const USER = { id: "1", username: "Iks", name: "", email: "iks@myx.example", emailVerified: true };
const BOB = { id: "bob", name: "bob" };
const YOU = { id: "you", name: "Iks" };
const BOTH = [YOU, BOB].map((player) => ({ ...player, away: false }));
const TEXT = "the quick brown fox jumps";

let newest: () => FakeSocket;
let store: ReturnType<typeof makeStore>;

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
  Element.prototype.scrollIntoView ??= () => {};
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.setAttribute("open", "");
  };
  HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
    this.removeAttribute("open");
  };
  newest = stubSocket({ answersPings: true });
  store = makeStore(memoryPreferences());
});

afterEach(() => {
  cleanup();
  store.dispatch(leaveRoom()); // or its timers would go on
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

/** The server, for a signed-in user or a guest. */
function fakeServer({ guest = false, room = "K7M2QX" } = {}) {
  const server = {
    tickets: [] as FakeRequest["body"][],
    uploads: [] as FakeRequest["body"][],
    runTickets: 0,
    recordings: true,
  };
  stubApi(({ path, body, method }) => {
    if (path === "/typing/race-tickets") {
      server.tickets.push(body);
      if (body.room === "HALF") return { status: 422, body: { code: "invalid-room", message: "" } };
      return { status: 201, body: { room: body.quick ? "" : room, ticket: "secret", url: "ws://race" } };
    }
    if (guest) return { status: 401 };
    if (path === "/me") return { status: 200, body: USER };
    if (path === "/me/preferences") return { status: 200, body: { entries: {} } };
    if (path === "/typing/settings") {
      if (method === "PUT") server.recordings = body.recordings as boolean;
      return method === "PUT" ? { status: 204 } : { status: 200, body: { recordings: server.recordings } };
    }
    if (path === "/typing/tickets") {
      server.runTickets += 1;
      return { status: 201, body: { id: "own", text: TEXT, startWithinSeconds: 600 } };
    }
    if (path === "/typing/sessions" && method === "POST") {
      server.uploads.push(body);
      const run = storedRun(body.session as FinishedSession);
      run.mode.activity = "compete";
      return { status: 201, body: run };
    }
    return { status: 200, body: { items: [], next: null } };
  });
  return server;
}

function renderApp(hash = "") {
  window.history.replaceState(null, "", `/${hash}`);
  render(
    <Provider store={store}>
      <App />
    </Provider>,
  );
}

/** The app in the friend's room, with whoever else is there. */
async function inRoom(state: Partial<RoomState> = {}, guest = false) {
  const server = fakeServer({ guest });
  renderApp("#race=K7M2QX");
  if (!guest) await screen.findByTitle("Iks");
  await vi.waitFor(() => expect(newest()).toBeDefined());
  act(() => newest().welcomes(roomState(state)));
  return server;
}
const says = (state: Partial<RoomState>) =>
  act(() => newest().says({ type: "state", data: roomState(state) }));
const session = () => store.getState().session;
const press = (key: string) =>
  act(() => void window.dispatchEvent(new KeyboardEvent("keydown", { key, cancelable: true })));
/** With a little time between the keys, as a record needs. */
const typeText = async (text: string) => {
  for (const key of text) {
    press(key);
    await act(() => new Promise((resolve) => setTimeout(resolve, 25)));
  }
};
const lanes = () =>
  within(screen.getByRole("list", { name: "Players" }))
    .getAllByRole("listitem")
    .map((lane) => lane.textContent);

describe("a private room", { timeout: 30_000 }, () => {
  it("opens from a friend's link, and races by the room's clock", async () => {
    const server = await inRoom({ players: BOTH, host: "bob" });
    expect(server.tickets).toEqual([{ room: "K7M2QX" }]);
    expect(newest().heard[0]).toEqual({ type: "enter", ticket: "secret" });
    expect(lanes()).toEqual(["Iksyou", "bob"]);
    expect(screen.getByText("bob starts the race.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Start the race" })).toBeNull();
    // No passage of the user's own is asked for, whatever they change meanwhile.
    act(() => void store.dispatch(settingsOpened()));
    fireEvent.click(screen.getByRole("switch", { name: "Numbers" }));
    expect(session().session.body.text).toBeNull();
    expect(server.runTickets).toBe(0);

    const race = raceOn(TEXT, 300, [YOU, BOB]);
    says({ players: BOTH, host: "bob", phase: "countdown", race, ticket: "run-ticket" });
    // The race closes what was open, and doesn't take keys before its start.
    expect(store.getState().shell.settings.open).toBe(false);
    expect(screen.getByRole("timer").textContent).toBe("1");
    press("t");
    expect(session().status).toBe("idle");
    expect(newest().of("keys")).toEqual([]);

    await vi.waitFor(() => expect(session().status).toBe("running"));
    await typeText(TEXT);
    expect(session().status).toBe("finished");
    const sent = newest().of("keys").flatMap(({ batch }) => batch.keys);
    expect(sent.map(({ key }) => key).join("")).toBe(TEXT);
    // Timed from the shared start, and the same in the record as in the room.
    const record = session().session;
    expect(sent.map(({ at }) => at)).toEqual(
      record.body.keyEvent.map(({ elapsedMs }) => expect.closeTo(elapsedMs, -1)),
    );
    expect(record.header).toMatchObject({
      activity: "compete",
      configuration: { completeOn: "textEnd", wordRange: 5 },
    });
    await vi.waitFor(() => expect(server.uploads).toHaveLength(1));
    expect(server.uploads[0].ticket).toBe("run-ticket");

    expect(screen.getByText("Waiting for the others to finish.")).toBeTruthy();
    const place = { recorded: false, accuracy: 100 };
    says({
      players: BOTH,
      host: "bob",
      places: [
        { ...YOU, ...place, place: 1, wpm: 90 },
        { ...BOB, ...place, place: 0, wpm: 20 },
      ],
    });
    expect(lanes()).toEqual(["1Iksyou90 wpm100%", "bobout100%"]);
    expect(screen.getByRole("region", { name: "Test results" })).toBeTruthy();
  });

  it("lets the host choose and start", async () => {
    await inRoom();
    fireEvent.click(screen.getByRole("button", { name: "Race: 2 words" }));
    fireEvent.click(screen.getByRole("option", { name: "Long quote" }));
    fireEvent.click(screen.getByRole("button", { name: "Numbers" }));
    fireEvent.click(screen.getByRole("button", { name: "Start the race" }));
    const [quote, numbers] = newest().of("setup").map(({ setup }) => setup);
    expect(quote).toMatchObject({ quote: "long", mode: { amount: 2 } });
    expect(numbers).toMatchObject({ quote: "", mode: { difficulty: { numbers: true } } });
    expect(newest().of("start")).toHaveLength(1);

    // A quote has no modifiers: it is typed as it was written.
    const { setup } = roomState();
    says({ setup: { ...setup, quote: "long" } });
    expect(screen.getByRole("button", { name: "Race: Long quote" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Numbers" })).toBeNull();
  });

  it("drops a run that the race didn't wait for", async () => {
    await inRoom({ players: BOTH });
    says({ players: BOTH, phase: "racing", race: raceOn(TEXT, 0, [YOU, BOB]) });
    await vi.waitFor(() => expect(session().status).toBe("running"));
    await typeText("the");
    says({ players: BOTH, places: [] });
    expect(session().status).toBe("idle");
    expect(session().session.body.text).toBeNull();
    expect(screen.queryByRole("region", { name: "Test results" })).toBeNull();
    expect(screen.getByRole("button", { name: "Next race" })).toBeTruthy();
  });

  it("shows a race that is on to somebody who comes late", async () => {
    await inRoom({ players: BOTH, host: "bob", phase: "racing", race: raceOn(TEXT, -500, [BOB]) });
    expect(screen.getByText("A race is on. You are in the next one.")).toBeTruthy();
    press("t");
    expect(session().status).toBe("idle");
    act(() =>
      newest().says({
        type: "progress",
        data: { lanes: [{ id: "bob", status: "typing", position: 10, wpm: 48 }] },
      }),
    );
    expect(lanes()).toEqual(["bob48 wpm", "Iksyou"]);
  });

  it("says so when the room has taken the player out", async () => {
    const race = raceOn(TEXT, -500, [YOU, BOB]);
    await inRoom({ players: BOTH, phase: "racing", race });
    await vi.waitFor(() => expect(session().status).toBe("running"));
    const lane = { position: 3, wpm: 20 };
    act(() =>
      newest().says({
        type: "progress",
        data: {
          lanes: [
            { id: "you", status: "out", ...lane },
            { id: "bob", status: "typing", ...lane },
          ],
        },
      }),
    );
    expect(screen.getByText("You are out of this race.")).toBeTruthy();
    expect(lanes()).toEqual(["Iksyouout", "bob20 wpm"]);
  });

  it("is left for a test of the user's own", async () => {
    const server = await inRoom();
    const room = newest();
    fireEvent.click(screen.getByRole("button", { name: "Leave" }));
    expect(room.closedWith).toBe(1000);
    expect(window.location.hash).toBe("");
    await vi.waitFor(() => expect(session().session.body.text).toBe(TEXT));
    expect(server.runTickets).toBe(1);
    expect(screen.queryByRole("region", { name: "Live race" })).toBeNull();
  });

  it("says what is wrong, and lets the user try again", async () => {
    await inRoom();
    act(() => newest().says({ type: "replaced", data: {} }));
    expect(screen.getByText("You opened this race in another tab.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Race here instead" }));
    await vi.waitFor(() => expect(FakeSocket.all).toHaveLength(2));

    act(() => newest().welcomes(roomState()));
    act(() => newest().breaks());
    expect(screen.getByText("Connection lost. Coming back")).toBeTruthy();
  });

  it("tells half a link from none", async () => {
    fakeServer();
    renderApp("#race=half");
    await screen.findByText("There is no room behind this link.");
    expect(screen.queryByRole("button", { name: "Try again" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Leave" }));
    expect(window.location.hash).toBe("");
  });
});

describe("recordings", () => {
  it("are shared until the user says otherwise", async () => {
    const server = fakeServer();
    renderApp();
    await screen.findByTitle("Iks");
    act(() => void store.dispatch(settingsOpened()));
    const shared = await screen.findByRole("switch", { name: "Let others race my runs" });
    expect(shared.getAttribute("aria-checked")).toBe("true");
    fireEvent.click(shared);
    await vi.waitFor(() => expect(server.recordings).toBe(false));
    expect(shared.getAttribute("aria-checked")).toBe("false");
    // The privacy page sends people to this setting, by its name.
    expect(privacyPage).toContain('"Let others race my runs"');
  });
});

describe("a quick match", { timeout: 30_000 }, () => {
  const QUICK = { quick: true, host: "" };

  async function inMatch() {
    const server = fakeServer({ guest: true });
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Activity: Measure" }));
    fireEvent.click(screen.getByRole("button", { name: "Race" }));
    fireEvent.click(await screen.findByRole("button", { name: "Quick match" }));
    await vi.waitFor(() => expect(newest()).toBeDefined());
    act(() =>
      newest().welcomes(
        roomState({ ...QUICK, startsAt: new Date(Date.now() + 20_000).toISOString() }),
      ),
    );
    return server;
  }

  it("waits, races a recording as a guest, and goes on to the next", async () => {
    const server = await inMatch();
    expect(server.tickets).toEqual([{ quick: true }]);
    expect(window.location.hash).toBe("");
    expect(screen.getByText("Looking for somebody to race. It starts in 20 s.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Copy the link" })).toBeNull();

    const recorded = { id: "recorded-1", name: "kim", recorded: true };
    const source = { title: "Walden", author: "Henry David Thoreau" };
    says({ ...QUICK, phase: "countdown", race: raceOn("the fox", 50, [YOU, recorded], { source }) });
    await vi.waitFor(() => expect(session().status).toBe("running"));
    // Long enough to be a run.
    await act(() => new Promise((resolve) => setTimeout(resolve, 400)));
    await typeText("the fox");
    expect(session().status).toBe("finished");

    const place = (n: number, wpm: number) => ({ place: n, wpm, accuracy: 100 });
    says({
      ...QUICK,
      phase: "over",
      places: [
        { ...recorded, ...place(1, 80) },
        { ...YOU, recorded: false, ...place(2, 60) },
      ],
    });
    expect(screen.getByText("From Walden by Henry David Thoreau")).toBeTruthy();
    expect(within(screen.getByRole("list", { name: "Players" })).getByLabelText("an earlier run")).toBeTruthy();
    expect(server.uploads).toEqual([]); // a guest's run isn't stored
    fireEvent.click(screen.getByRole("button", { name: "Next match" }));
    expect(newest().of("next")).toHaveLength(1);
  });
});
