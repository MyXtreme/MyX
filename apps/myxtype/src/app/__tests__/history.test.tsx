// @vitest-environment jsdom
/**
 * Stored runs through the real app, against a fake server: the result card
 * once the server has answered, the history in the account overlay, and a
 * past run's card.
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
import { memoryPreferences } from "@myx/shell";
import type { FinishedSession } from "@myx/typing-core";
import App from "../App";
import {
  sessionFinished,
  sessionStarted,
} from "../../features/session/state/sessionSlice";
import { wordRangeChosen } from "../../features/session/preferences/typingPrefsSlice";
import type { TypingRun } from "../../store/api";
import { makeStore } from "../../store/store";
import { stubApi } from "./fakeApi";
import { finishedSession, storedRun } from "./fakeRuns";

const USER = {
  id: "1",
  username: "Iks",
  name: "",
  email: "iks@myx.example",
  emailVerified: true,
};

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
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** Keeps the runs it is sent; `judge` turns each into the stored one. */
function fakeServer(
  judge: (session: FinishedSession) => TypingRun | { refuse: string } = storedRun,
) {
  const stored: { run: TypingRun; session: FinishedSession }[] = [];
  let signedIn = true;
  const PAGE = 2;
  stubApi(({ method, path, query, body }) => {
    if (path === "/auth/sign-out") {
      signedIn = false;
      return { status: 204 };
    }
    if (!signedIn) return { status: 401 };
    if (path === "/me") return { status: 200, body: USER };
    if (path === "/me/preferences") return { status: 200, body: { entries: {} } };
    if (method === "POST") {
      const session = body.session as FinishedSession;
      const run = judge(session);
      if ("refuse" in run) {
        return { status: 422, body: { code: run.refuse, message: "" } };
      }
      stored.unshift({ run, session });
      return { status: 201, body: run };
    }
    if (path === "/typing/sessions") {
      // By key, as the real one: a run stored meanwhile must not shift a page.
      const runs = stored.map(({ run }) => run);
      const from = runs.findIndex(({ id }) => id === query.get("cursor")) + 1;
      const items = runs.slice(from, from + PAGE);
      const next = from + PAGE < runs.length ? items.at(-1)!.id : null;
      return { status: 200, body: { items, next } };
    }
    const past = stored.find(({ run }) => path.endsWith(`/${run.id}`));
    return past
      ? { status: 200, body: past }
      : { status: 404, body: { code: "not-found", message: "" } };
  });
  return {
    store: (session: FinishedSession, changes?: Partial<TypingRun>) =>
      stored.unshift({ run: storedRun(session, changes), session }),
  };
}

/** The app, once it knows who is signed in; "Sign in" is nobody. */
async function openApp(account = USER.username) {
  const store = makeStore(memoryPreferences());
  render(
    <Provider store={store}>
      <App />
    </Provider>,
  );
  await screen.findByTitle(account);
  return store;
}

type Store = Awaited<ReturnType<typeof openApp>>;
const finish = (store: Store, session: FinishedSession) =>
  act(() => void store.dispatch(sessionFinished(session)));
const card = () => screen.getByRole("region", { name: "Test results" });
const headline = () =>
  within(card())
    .getAllByRole("tab")
    .map((tab) => tab.textContent);

async function openHistory() {
  fireEvent.click(screen.getByRole("button", { name: "Account" }));
  const dialog = await screen.findByRole("dialog", { name: "Account" });
  await within(dialog).findByRole("heading", { name: "History" });
  return dialog;
}

describe("a finished run", () => {
  it("shows the server's numbers, its verdict and the details", async () => {
    fakeServer((session) => {
      const run = storedRun(session, { personalBest: true });
      run.metrics.summary.wpm = 123; // unlike the local 76, to tell them apart
      return run;
    });
    vi.spyOn(console, "error").mockImplementation(() => {}); // reports the 123
    const store = await openApp();
    finish(store, finishedSession("a"));
    expect(headline()).toEqual(["WPM76", "ACC93%"]);

    const [tag] = await screen.findAllByText("verified · personal best");
    expect(tag.title).toMatch(/replayed every key/);
    expect(headline()).toEqual(["WPM123", "ACC93%"]);

    fireEvent.click(screen.getByRole("button", { name: "Metrics" }));
    const sheet = screen.getByRole("dialog", { name: "Metrics" });
    expect(within(sheet).getByText("More")).toBeTruthy();
    const terms = within(sheet).getAllByRole("term", { hidden: true });
    expect(terms.map((term) => term.textContent)).toContain("Burst WPM");
  });

  it("keeps the local numbers when the server refuses it", async () => {
    fakeServer(() => ({ refuse: "inconsistent-session" }));
    const store = await openApp();
    finish(store, finishedSession("a"));
    await screen.findAllByText("not counted");
    expect(headline()).toEqual(["WPM76", "ACC93%"]);
    expect(screen.queryByText("More")).toBeNull();
  });

  it("asks for a reload when the page is too old", async () => {
    fakeServer(() => ({ refuse: "update-client" }));
    const store = await openApp();
    finish(store, finishedSession("a"));
    await screen.findAllByText("reload to save");
  });

  it("says nothing about the server to a signed-out user", async () => {
    stubApi();
    const store = await openApp("Sign in");
    finish(store, finishedSession("a"));
    for (const tag of within(card()).getAllByRole("status")) {
      expect(tag.textContent).toBe("");
    }
  });

  it("gets a new text on retry when the settings changed meanwhile", async () => {
    stubApi();
    const store = await openApp("Sign in");
    const session = finishedSession("a");
    const textNow = () => store.getState().session.session.body.text;
    act(() => void store.dispatch(wordRangeChosen(25)));

    finish(store, session);
    fireEvent.click(screen.getByRole("button", { name: /same text again/ }));
    expect(textNow()).toBe(session.body.text);

    finish(store, session);
    act(() => void store.dispatch(wordRangeChosen(50)));
    fireEvent.click(screen.getByRole("button", { name: /same text again/ }));
    expect(textNow()?.split(" ")).toHaveLength(50);
  });
});

describe("the history", () => {
  it("lists runs a page at a time and opens one's card", async () => {
    const server = fakeServer();
    const today = new Date();
    today.setHours(0, 0, 1);
    server.store(finishedSession("old", Date.parse("2025-03-04T12:00:00")));
    server.store(finishedSession("mid", today.getTime() - 60_000), {
      verdict: "flagged",
    });
    server.store(finishedSession("new", today.getTime()), {
      personalBest: true,
      mode: {
        activity: "measure",
        completeOn: "timeEnd",
        amount: 30,
        difficulty: { punctuation: false, numbers: true, uppercase: false },
      },
    });
    const store = await openApp();
    const dialog = await openHistory();

    const [newest] = await within(dialog).findAllByRole("button", { name: /wpm/ });
    expect(newest.textContent).toMatch(/^76 wpm93%30 s · numbers/);
    expect(within(newest).getByRole("img", { name: "personal best" })).toBeTruthy();
    const yesterday = within(dialog).getByRole("group", { name: "Yesterday" });
    expect(yesterday.textContent).toContain("not ranked");

    fireEvent.click(within(dialog).getByRole("button", { name: "Load more" }));
    const old = await within(dialog).findByRole("group", { name: "4 Mar 2025" });
    expect(within(dialog).queryByRole("button", { name: "Load more" })).toBeNull();

    fireEvent.click(within(old).getByRole("button"));
    expect(dialog.hasAttribute("open")).toBe(false);
    await screen.findByText(/2025.* · 25 words/);
    expect(headline()).toEqual(["WPM76", "ACC93%"]);
    expect(screen.queryByRole("button", { name: "Next test" })).toBeNull();

    // Its own views work, and leaving brings the test back.
    fireEvent.click(within(card()).getAllByRole("tab")[1]);
    expect(store.getState().resultView.view).toBe("inspect");
    fireEvent.click(screen.getByRole("button", { name: "Back to the test" }));
    expect(screen.queryByRole("region", { name: "Test results" })).toBeNull();
    expect(screen.getByRole("group", { name: "Test settings" })).toBeTruthy();
    expect(store.getState().resultView.view).toBe("graph");
  });

  it("shows a run finished since it was last open", async () => {
    fakeServer();
    const store = await openApp();
    const dialog = await openHistory();
    await within(dialog).findByText(/Runs you finish/);
    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));

    finish(store, finishedSession("a"));
    await screen.findAllByText("verified");
    await openHistory();
    expect(await within(dialog).findByRole("button", { name: /wpm/ })).toBeTruthy();
  });

  it("drops an unfinished test, and closes with the account", async () => {
    const server = fakeServer();
    server.store(finishedSession("a"));
    const store = await openApp();
    act(() => void store.dispatch(sessionStarted()));
    const dialog = await openHistory();
    fireEvent.click(await within(dialog).findByRole("button", { name: /wpm/ }));
    await screen.findByRole("region", { name: "Test results" });
    expect(store.getState().session.status).toBe("idle");

    await openHistory();
    fireEvent.click(within(dialog).getByRole("button", { name: "Sign out" }));
    await screen.findByTitle("Sign in");
    expect(screen.queryByRole("region", { name: "Test results" })).toBeNull();
    expect(screen.getByRole("group", { name: "Test settings" })).toBeTruthy();
  });

  it("offers a way back from a run it can't load", async () => {
    const server = fakeServer();
    const session = finishedSession("a");
    server.store(session);
    session.header.reason = "force-exit" as never; // no longer a valid record
    await openApp();
    const dialog = await openHistory();
    fireEvent.click(await within(dialog).findByRole("button", { name: /wpm/ }));
    await screen.findByText("Can't load this run right now");
    fireEvent.click(screen.getByRole("button", { name: "Back to the test" }));
    expect(screen.getByRole("group", { name: "Test settings" })).toBeTruthy();
  });
});
