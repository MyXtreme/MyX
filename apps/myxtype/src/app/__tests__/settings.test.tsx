// @vitest-environment jsdom
/**
 * The shared settings overlay through the real app: the gear opens it, the
 * General section changes shell state, MyXtype's sections change typing
 * state, and keys pressed inside never reach the test.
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
import App from "../App";
import { makeStore } from "../../store/store";
import { stubApi } from "./fakeApi";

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
  vi.useRealTimers();
});

const press = (key: string, gapMs = 120) =>
  act(() => {
    window.dispatchEvent(new KeyboardEvent("keydown", { key }));
    vi.advanceTimersByTime(gapMs);
  });

function renderApp() {
  const storage = memoryPreferences();
  const store = makeStore(storage);
  render(
    <Provider store={store}>
      <App />
    </Provider>,
  );
  return { store, storage };
}

function openSettings() {
  fireEvent.click(screen.getByRole("button", { name: "Settings" }));
  return screen.getByRole("dialog", { name: "Settings" });
}

/** Opens the select named `label` and clicks one of its options. */
function choose(dialog: HTMLElement, label: string, option: string) {
  fireEvent.click(within(dialog).getByRole("button", { name: `${label}: ${current(dialog, label)}` }));
  const list = within(dialog).getByRole("listbox", { name: label });
  fireEvent.click(within(list).getByRole("option", { name: option }));
}

/** The value a select shows, from its "Label: Value" accessible name. */
function current(dialog: HTMLElement, label: string) {
  const trigger = within(dialog)
    .getAllByRole("button")
    .find((button) => button.getAttribute("aria-label")?.startsWith(`${label}: `));
  if (!trigger) throw new Error(`No select named ${label}`);
  return trigger.getAttribute("aria-label")!.slice(label.length + 2);
}

describe("settings overlay", () => {
  it("opens from the gear and closes with the close button", () => {
    const { store } = renderApp();
    const dialog = openSettings();
    expect(dialog.hasAttribute("open")).toBe(true);
    expect(store.getState().shell.settings.open).toBe(true);

    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    expect(dialog.hasAttribute("open")).toBe(false);
    expect(store.getState().shell.settings.open).toBe(false);
  });

  it("fades out before it closes, still showing what it showed", async () => {
    const { store } = renderApp();
    const dialog = openSettings();
    let end = () => {};
    const finished = new Promise<void>((resolve) => (end = resolve));
    // jsdom animates nothing, so the closing animation is played by hand.
    dialog.getAnimations = () =>
      [
        { effect: { target: dialog }, finished },
        { effect: { target: document.body }, finished: new Promise(() => {}) },
      ] as unknown as Animation[];

    // Escape: the browser asks first, and would close at once if let.
    expect(fireEvent(dialog, new Event("cancel", { cancelable: true }))).toBe(false);
    expect(store.getState().shell.settings.open).toBe(false);
    expect(dialog.hasAttribute("open")).toBe(true);
    expect(dialog.dataset.closing).toBe("");
    expect(within(dialog).getByRole("button", { name: /^Theme: / })).toBeTruthy();

    // Opened again on its way out: it stays.
    openSettings();
    expect(dialog.dataset.closing).toBeUndefined();
    await act(async () => end());
    expect(dialog.hasAttribute("open")).toBe(true);

    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    await act(async () => {});
    expect(dialog.hasAttribute("open")).toBe(false);
    expect(within(dialog).queryByRole("button", { name: /^Theme: / })).toBeNull();
  });

  it("changes typing appearance and results preferences and keeps them", () => {
    const { store, storage } = renderApp();
    const dialog = openSettings();

    choose(dialog, "Caret motion", "Flow");
    choose(dialog, "Font size", "Small");
    choose(dialog, "Visible lines", "2 lines");
    choose(dialog, "Progress", "Top bar");
    choose(dialog, "Burst speed window", "5 s");
    choose(dialog, "Restart key", "Enter");

    const prefs = store.getState().typingPrefs;
    expect(prefs.appearance).toMatchObject({
      caretMotion: "flow",
      fontSize: "small",
      visibleLines: 2,
      progress: "bar",
    });
    expect(prefs.results.speed.windows.burstWindowSec).toBe(5);
    expect(prefs.restartKey).toBe("Enter");
    expect(storage.data["myxtype.typingPrefs"]).toMatchObject({
      appearance: { caretMotion: "flow", fontSize: "small" },
      restartKey: "Enter",
    });
    expect(current(dialog, "Caret motion")).toBe("Flow");
  });

  it("starts small on a phone and keeps the size chosen there apart", () => {
    const media = vi.spyOn(window, "matchMedia").mockImplementation(
      (query) =>
        ({
          matches: query.includes("max-width"),
          media: query,
          addEventListener: () => {},
          removeEventListener: () => {},
        }) as unknown as MediaQueryList,
    );
    try {
      const { store } = renderApp();
      const dialog = openSettings();
      expect(current(dialog, "Font size")).toBe("Small");
      choose(dialog, "Font size", "Medium");
      expect(store.getState().typingPrefs.appearance).toMatchObject({
        fontSize: "large",
        smallScreenFontSize: "medium",
      });
    } finally {
      cleanup();
      media.mockRestore();
    }
  });

  it("picks the test length from grouped time and word choices", () => {
    const { store } = renderApp();
    const dialog = openSettings();

    choose(dialog, "Length", "50 words");
    const { config } = store.getState().typingPrefs;
    expect(config).toMatchObject({ completeOn: "textEnd", wordRange: 50 });
    // The listener brings a passage that fits, as with the config bar.
    expect(store.getState().session.session.body.text?.split(" ")).toHaveLength(50);

    choose(dialog, "Length", "60 seconds");
    expect(store.getState().typingPrefs.config).toMatchObject({
      completeOn: "timeEnd",
      duration: 60,
    });
  });

  it("takes a time and a word count of the user's own", () => {
    const { store, storage } = renderApp();
    const dialog = openSettings();
    const time = within(dialog).getByRole("textbox", { name: "Custom time" });
    const words = within(dialog).getByRole("textbox", { name: "Custom word count" });
    const enter = (field: HTMLElement, value: string) => {
      fireEvent.change(field, { target: { value } });
      fireEvent.blur(field);
    };
    const config = () => store.getState().typingPrefs.config;

    enter(time, "45");
    expect(config()).toMatchObject({ completeOn: "timeEnd", duration: 45 });
    expect(current(dialog, "Length")).toBe("45 seconds");
    // It stays on offer, in the bar too, beside the usual ones.
    choose(dialog, "Length", "15 seconds");
    choose(dialog, "Length", "45 seconds");
    const bar = screen.getByRole("group", { name: "Test settings" });
    expect(within(bar).getByRole("button", { name: "45", hidden: true })).toBeTruthy();

    enter(words, "4o0"); // digits only
    expect(config()).toMatchObject({ completeOn: "textEnd", wordRange: 40 });
    expect(store.getState().session.session.body.text?.split(" ")).toHaveLength(40);
    enter(words, "9999"); // the limit
    expect((words as HTMLInputElement).value).toBe("500");
    expect(config().wordRange).toBe(500);
    expect(storage.data["myxtype.typingPrefs"]).toMatchObject({
      customLengths: { duration: 45, wordRange: 500 },
    });

    // Escape brings back what was there; empty takes the length away.
    fireEvent.change(words, { target: { value: "7" } });
    fireEvent.keyDown(words, { key: "Escape" });
    fireEvent.blur(words);
    expect(config().wordRange).toBe(500);
    enter(words, "");
    expect(config()).toMatchObject({ completeOn: "textEnd", wordRange: 25 });
    expect(current(dialog, "Length")).toBe("25 words");
  });

  it("switches modifiers and the start-line animation", () => {
    const { store } = renderApp();
    const dialog = openSettings();
    const cue = () => document.querySelectorAll("#main span[data-visible]");
    expect(cue()).toHaveLength(2);

    const animation = within(dialog).getByRole("switch", {
      name: "Start-line animation",
    });
    fireEvent.click(animation);
    expect(animation.getAttribute("aria-checked")).toBe("false");
    expect(store.getState().typingPrefs.appearance.startLineCue).toBe(false);
    expect(cue()).toHaveLength(0);

    fireEvent.click(within(dialog).getByRole("switch", { name: "Numbers" }));
    expect(store.getState().typingPrefs.config.difficulty.numbers).toBe(true);
  });

  it("hides the others' carets in a live race", () => {
    const { store } = renderApp();
    const dialog = openSettings();
    fireEvent.click(within(dialog).getByRole("switch", { name: "Others' carets" }));
    expect(store.getState().typingPrefs.rivalCarets).toBe(false);
    // Their own runs are an account's business.
    expect(within(dialog).queryByRole("switch", { name: "Let others race my runs" })).toBeNull();
  });

  it("applies the theme to the whole document and keeps it", () => {
    const { store, storage } = renderApp();
    expect(document.documentElement.dataset.theme).toBe("iron-gall-old");

    choose(openSettings(), "Theme", "Dark");
    expect(store.getState().shell.preferences.theme).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(storage.data["shell.preferences"]).toEqual({ theme: "dark" });
  });

  it("keeps keys pressed in the overlay out of the test", () => {
    const { store } = renderApp();
    const dialog = openSettings();
    const text = store.getState().session.session.body.text ?? "";

    press(text[0]);
    expect(store.getState().session.status).toBe("idle");

    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    press(text[0]);
    expect(store.getState().session.status).toBe("running");
  });

  it("closes only the open list on Escape", () => {
    renderApp();
    const dialog = openSettings();
    fireEvent.click(within(dialog).getByRole("button", { name: /^Theme: / }));
    const list = within(dialog).getByRole("listbox", { name: "Theme" });

    // Cancelled, so the native dialog does not close with the list.
    const notCancelled = fireEvent.keyDown(list, { key: "Escape" });
    expect(notCancelled).toBe(false);
    expect(within(dialog).queryByRole("listbox")).toBeNull();
    expect(dialog.hasAttribute("open")).toBe(true);
  });
});
