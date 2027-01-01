// @vitest-environment jsdom
/**
 * End-to-end flow through the real app and store: pick a word test, type it
 * with window key events, see the result card, retry with the same text.
 */
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { Provider } from "react-redux";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { memoryPreferences, selectLayoutMode } from "@myx/shell";
import App from "../App";
import { makeStore } from "../../store/store";
import { stubApi } from "./fakeApi";
import { restartKeyChanged } from "../../features/session/preferences/typingPrefsSlice";
import { selectSessionResults } from "../../features/results/state/selectors";

beforeEach(() => {
  stubApi();
  vi.useFakeTimers({ now: new Date("2026-01-01T00:00:00Z") });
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
});

const press = (key: string, gapMs = 120) =>
  act(() => {
    window.dispatchEvent(new KeyboardEvent("keydown", { key }));
    vi.advanceTimersByTime(gapMs);
  });

// Every keystroke re-renders the whole App (charts included) inside its own
// act(): the input handler needs that render before the next key, so the keys
// cannot be batched. A run is ~2-3 s alone but several times that when turbo
// runs the workspace's test suites in parallel, so these flow suites get a
// longer budget than Vitest's 5 s default. Other suites keep the default.
const FLOW_TIMEOUT_MS = 30_000;

describe("before a test", () => {
  const renderApp = () =>
    render(
      <Provider store={makeStore(memoryPreferences())}>
        <App />
      </Provider>,
    );

  it("names the activity, and offers only those that are built", () => {
    renderApp();
    expect(screen.getByRole("button", { name: "Words" })).toBeTruthy();
    const activity = screen.getByRole("button", { name: "Activity: Measure" });
    expect(activity.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(activity);
    expect(activity.getAttribute("aria-expanded")).toBe("true");
    for (const name of ["Measure", "Race"]) {
      expect(screen.getByRole("button", { name })).toBeTruthy();
    }
    for (const name of ["Practice", "Explore"]) {
      expect(screen.queryByRole("button", { name })).toBeNull();
    }
  });
});

describe("on a phone", { timeout: FLOW_TIMEOUT_MS }, () => {
  const isPhone = (query: string) =>
    query === "(any-pointer: coarse)" || query.includes("max-width");
  let media: { mockRestore: () => void };

  beforeEach(() => {
    media = vi.spyOn(window, "matchMedia").mockImplementation(
      (query) =>
        ({
          matches: isPhone(query),
          media: query,
          addEventListener: () => {},
          removeEventListener: () => {},
        }) as unknown as MediaQueryList,
    );
  });
  afterEach(() => {
    cleanup();
    media.mockRestore();
  });

  const renderApp = (store = makeStore(memoryPreferences())) => {
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );
    return store;
  };

  it("types with the on-screen keyboard, which only changes a field's text", () => {
    const store = renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Words" }));
    fireEvent.click(screen.getByRole("button", { name: "25" }));
    fireEvent.click(screen.getByRole("button", { name: /Tap to type/ }));
    const field = screen.getByLabelText<HTMLInputElement>("Type the test here");
    expect(document.activeElement).toBe(field);
    expect(screen.queryByRole("button", { name: /Tap to type/ })).toBeNull();

    const enter = (value: string) => {
      // Android names no key; the text says what was typed.
      fireEvent.keyDown(field, { key: "Unidentified", keyCode: 229 });
      fireEvent.input(field, { target: { value } });
      act(() => vi.advanceTimersByTime(300));
    };
    const text = store.getState().session.session.body.text ?? "";
    const [first, ...rest] = text.split(" ");
    enter(`${field.value}${first}`); // a whole word, from a suggestion
    enter(`${field.value}#`);
    enter(field.value.slice(0, -1));
    for (const word of rest) enter(`${field.value} ${word}`);

    const { status, session } = store.getState().session;
    expect(status).toBe("finished");
    expect(session.body.typed).toBe(text);
    expect(session.body.summary.gross.totalBackspaces).toBe(1);
    expect(session.body.keyEvent.some(({ key }) => key === "Unidentified")).toBe(false);
  });

  it("keeps the keyboard's field through a restart", () => {
    const store = renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Tap to type/ }));
    press("a");
    expect(store.getState().session.status).toBe("running");
    fireEvent.click(screen.getByRole("button", { name: /restart/ }));
    expect(store.getState().session.status).toBe("idle");
    expect(document.activeElement).toBe(screen.getByLabelText("Type the test here"));
  });
});

describe("on a tablet", { timeout: FLOW_TIMEOUT_MS }, () => {
  let media: { mockRestore: () => void };

  beforeEach(() => {
    media = vi.spyOn(window, "matchMedia").mockImplementation(
      (query) =>
        ({
          // Its trackpad is the main pointer; its touch still counts.
          matches: query === "(any-pointer: coarse)",
          media: query,
          addEventListener: () => {},
          removeEventListener: () => {},
        }) as unknown as MediaQueryList,
    );
  });
  afterEach(() => {
    cleanup();
    media.mockRestore();
  });

  it("only mentions the on-screen keyboard until it is turned on here", () => {
    const storage = memoryPreferences();
    const store = makeStore(storage);
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );
    const button = () => screen.queryByRole("button", { name: /Tap to type/ });
    expect(screen.getByText(/on-screen one in settings/)).toBeTruthy();
    expect(button()).toBeNull();
    expect(screen.queryByLabelText("Type the test here")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    fireEvent.click(screen.getByRole("switch", { name: "On-screen keyboard" }));
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByText(/on-screen one in settings/)).toBeNull();
    expect(button()).toBeTruthy();
    // Kept on the device, apart from what the account gets.
    expect(storage.data["myxtype.device"]).toEqual({ onScreenKeyboard: true });
    expect(storage.data["myxtype.typingPrefs"]).toBeUndefined();

    // A run on a real keyboard: nothing left to press by accident.
    const text = store.getState().session.session.body.text ?? "";
    press(text[0]);
    expect(store.getState().session.status).toBe("running");
    expect(button()).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: /restart/ }));

    // Opened by choice: it can be opened again in the middle of a run.
    fireEvent.click(button()!);
    const field = screen.getByLabelText("Type the test here");
    expect(document.activeElement).toBe(field);
    press("a");
    expect(button()).toBeNull();
    act(() => field.blur());
    expect(store.getState().session.status).toBe("running");
    expect(button()).toBeTruthy();
  });
});

describe("typing flow", { timeout: FLOW_TIMEOUT_MS }, () => {
  it("types a 25-word test to the result card and retries it", () => {
    const store = makeStore(memoryPreferences());
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );

    // Settings: a 25-word test brings a 25-word passage.
    fireEvent.click(screen.getByRole("button", { name: "Words" }));
    fireEvent.click(screen.getByRole("button", { name: "25" }));
    const text = store.getState().session.session.body.text ?? "";
    expect(text.split(" ")).toHaveLength(25);

    press(text[0]);
    expect(store.getState().session.status).toBe("running");
    expect(selectLayoutMode(store.getState())).toBe("focused");

    // One typo, corrected, then the rest.
    press("#");
    press("Backspace");
    for (const character of text.slice(1)) press(character);

    const state = store.getState();
    expect(state.session.status).toBe("finished");
    expect(selectLayoutMode(state)).toBe("normal");
    const { status, results } = selectSessionResults(state);
    expect(status).toBe("ready");
    expect(state.session.session.header.configuration.completeOn).toBe("textEnd");
    expect(state.session.session.body.summary.gross.totalBackspaces).toBe(1);
    expect(results?.mistakes.events).toHaveLength(1);
    // The mistake was fixed: raw speed counts it, accuracy does not.
    expect(results?.summary.accuracy).toBe(100);
    expect(results?.summary.rawWpm).toBeGreaterThan(results?.summary.wpm ?? 0);
    expect(screen.getByRole("group", { name: "Next actions" })).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Reset: same text again" }));
    expect(store.getState().session.status).toBe("idle");
    expect(store.getState().session.session.body.text).toBe(text);
  });

  it("types word by word: extras, an early space, ignored spaces", () => {
    const store = makeStore(memoryPreferences());
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Words" }));
    fireEvent.click(screen.getByRole("button", { name: "25" }));
    const text = store.getState().session.session.body.text ?? "";
    const [first, second, ...rest] = text.split(" ");

    // A space before any letter neither starts nor skips anything.
    press(" ");
    expect(store.getState().session.status).toBe("idle");

    // Two letters past the first word's end, then on.
    for (const character of first + "zz ") press(character);
    // One letter of the second word, then a space skips the rest of it;
    // the repeated space is ignored.
    press(second[0]);
    press(" ");
    press(" ");
    for (const character of rest.join(" ")) press(character);

    const { status, results } = selectSessionResults(store.getState());
    expect(status).toBe("ready");
    const types = results?.mistakes.events.map((mistake) => mistake.type) ?? [];
    expect(types.filter((type) => type === "extra")).toHaveLength(2);
    expect(types.filter((type) => type === "miss")).toHaveLength(second.length - 1);
    expect(types).toHaveLength(2 + second.length - 1);
    expect(store.getState().session.session.body.typed).toBe(
      [first + "zz", second[0], ...rest].join(" "),
    );
  });

  it("drops a running test for a new one with the restart key or button", () => {
    const store = makeStore(memoryPreferences());
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );
    const textNow = () => store.getState().session.session.body.text ?? "";
    const statusNow = () => store.getState().session.status;
    const typedShown = () =>
      document.querySelectorAll('#main [class*="correctChar"]').length;
    const startTyping = () => {
      for (const character of textNow().slice(0, 5)) press(character);
      expect(statusNow()).toBe("running");
      expect(typedShown()).toBe(5);
    };

    // Before a run there is nothing to drop, and Tab moves the focus.
    const first = textNow();
    const idleTab = new KeyboardEvent("keydown", { key: "Tab", cancelable: true });
    act(() => void window.dispatchEvent(idleTab));
    expect(idleTab.defaultPrevented).toBe(false);
    expect(textNow()).toBe(first);
    expect(screen.queryByRole("button", { name: /restart/ })).toBeNull();

    startTyping();
    press("Tab");
    expect(statusNow()).toBe("idle");
    expect(selectLayoutMode(store.getState())).toBe("normal");
    expect(textNow()).not.toBe(first);
    expect(typedShown()).toBe(0);

    // The next run starts clean, and only the chosen key ends it.
    act(() => void store.dispatch(restartKeyChanged("Escape")));
    startTyping();
    press("Tab");
    expect(statusNow()).toBe("running");
    press("Escape");
    expect(statusNow()).toBe("idle");

    startTyping();
    fireEvent.click(screen.getByRole("button", { name: "restart Esc" }));
    expect(statusNow()).toBe("idle");
    // The dropped runs' timers are gone: none of them ends as a result.
    act(() => void vi.advanceTimersByTime(120_000));
    expect(statusNow()).toBe("idle");
  });

  it("ends a timed test when its time is up", () => {
    const store = makeStore(memoryPreferences());
    render(
      <Provider store={store}>
        <App />
      </Provider>,
    );
    fireEvent.click(screen.getByRole("button", { name: /^Time/ }));
    fireEvent.click(screen.getByRole("button", { name: "15" }));
    const text = store.getState().session.session.body.text ?? "";

    for (const character of text.slice(0, 30)) press(character, 200);
    expect(store.getState().session.status).toBe("running");
    act(() => {
      vi.advanceTimersByTime(15_000);
    });

    const { status, results } = selectSessionResults(store.getState());
    expect(status).toBe("ready");
    expect(store.getState().session.session.header.reason).toBe("timeEnd");
    expect(results?.speed.series.at(-1)?.t).toBeLessThanOrEqual(15);
    // 30 keys take 6 s, then nobody types: away for the rest.
    expect(results?.summary.afkPercent).toBeGreaterThan(50);
  });
});
