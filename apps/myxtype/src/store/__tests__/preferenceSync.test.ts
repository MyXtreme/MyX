// @vitest-environment jsdom
/**
 * Preferences between browsers of one account, against a fake server that
 * keeps the contract: the newest change stays, a future one counts as now.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  memoryPreferences,
  myxApi,
  selectTheme,
  themeChanged,
  type Theme,
} from "@myx/shell";
import { DEFAULT_TYPING_SESSION } from "@myx/typing-core";
import { stubApi } from "../../app/__tests__/fakeApi";
import {
  durationChosen,
  fontSizeChanged,
  wordRangeChosen,
} from "../../features/session/preferences/typingPrefsSlice";
import {
  sessionFinished,
  sessionStarted,
} from "../../features/session/state/sessionSlice";
import { ensureText } from "../../features/session/state/textThunks";
import { makeStore, type AppStore } from "../store";

type Entry = { value: unknown; updatedAt: string };

const HOUR = 3_600_000;

function fakeServer() {
  const accounts: Record<string, Record<string, Entry>> = {};
  const server = {
    /** Who the browser's cookie belongs to. */
    user: null as string | null,
    online: true,
    /** How far the browsers' clock runs ahead of the server's. */
    skewMs: 0,
    entries: (user: string) => (accounts[user] ??= {}),
    puts: () => requests.filter((r) => r.method === "PUT"),
  };
  const requests = stubApi(({ method, path, body }) => {
    if (!server.online) throw new TypeError("network down");
    if (path === "/auth/sign-in") {
      server.user = String(body.email);
      return { status: 200, body: {} };
    }
    if (path === "/auth/sign-out") {
      server.user = null;
      return { status: 204 };
    }
    if (server.user === null) {
      return { status: 401, body: { code: "unauthenticated", message: "" } };
    }
    if (path === "/me") return { status: 200, body: { id: server.user } };
    const entries = server.entries(server.user);
    if (method === "GET") return { status: 200, body: { entries } };
    const { key, value, updatedAt } = body as Entry & { key: string };
    const time = Math.min(Date.parse(updatedAt), Date.now() - server.skewMs);
    if (!entries[key] || time >= Date.parse(entries[key].updatedAt)) {
      entries[key] = { value, updatedAt: new Date(time).toISOString() };
    }
    return { status: 204 };
  });
  return server;
}

/** Lets requests, and the delay before an upload, finish. */
const settle = () => vi.advanceTimersByTimeAsync(2000);

type Storage = ReturnType<typeof memoryPreferences>;

/** Loads the page in the browser that `storage` belongs to. */
async function openPage(storage: Storage) {
  const store = makeStore(storage);
  store.dispatch(ensureText());
  void store.dispatch(myxApi.endpoints.getMe.initiate());
  await settle();
  return store;
}

async function signIn(store: AppStore, user: string) {
  void store.dispatch(
    myxApi.endpoints.signIn.initiate({ email: user, password: "secret" }),
  );
  await settle();
}

async function signOut(store: AppStore) {
  await store.dispatch(myxApi.endpoints.signOut.initiate());
  // The app's views refetch the user after the cache reset; do it for them.
  void store.dispatch(myxApi.endpoints.getMe.initiate());
  await settle();
}

async function pickTheme(store: AppStore, theme: Theme) {
  store.dispatch(themeChanged(theme));
  await settle();
}

const themeOf = (store: AppStore) => selectTheme(store.getState());
const textOf = (store: AppStore) => store.getState().session.session.body.text;

let server: ReturnType<typeof fakeServer>;

beforeEach(() => {
  vi.useFakeTimers({ now: new Date("2026-12-27T10:00:00Z") });
  server = fakeServer();
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("signing in", () => {
  it("brings a theme changed in another browser", async () => {
    const a = await openPage(memoryPreferences());
    await signIn(a, "iks");
    await pickTheme(a, "dark");

    server.user = null; // browser B has no cookie yet
    const storage = memoryPreferences();
    const b = await openPage(storage);
    expect(themeOf(b)).toBe("iron-gall-old");
    await signIn(b, "iks");
    expect(themeOf(b)).toBe("dark");
    expect(storage.data["shell.preferences"]).toEqual({ theme: "dark" });
  });

  it("prefers the account to a newer change made signed out", async () => {
    server.entries("iks")["shell.preferences"] = {
      value: { theme: "dark" },
      updatedAt: "2026-01-01T00:00:00Z",
    };
    const store = await openPage(memoryPreferences());
    await pickTheme(store, "type-writer");
    await signIn(store, "iks");
    expect(themeOf(store)).toBe("dark");
    expect(server.puts()).toEqual([]);
  });

  it("prefers the account again after signing out and back in", async () => {
    const store = await openPage(memoryPreferences());
    await signIn(store, "iks");
    await pickTheme(store, "dark");
    await signOut(store);
    await pickTheme(store, "type-writer");
    await signIn(store, "iks");
    expect(themeOf(store)).toBe("dark");
  });

  it("gives a new account this browser's settings, but not defaults", async () => {
    const store = await openPage(memoryPreferences());
    await pickTheme(store, "dark");
    await signIn(store, "iks");
    expect(server.entries("iks")).toMatchObject({
      "shell.preferences": { value: { theme: "dark" } },
    });
    expect(Object.keys(server.entries("iks"))).toEqual(["shell.preferences"]);
  });

  it("never mixes two users of one browser", async () => {
    server.entries("ada")["shell.preferences"] = {
      value: { theme: "type-writer" },
      updatedAt: "2026-01-01T00:00:00Z",
    };
    const store = await openPage(memoryPreferences());
    await signIn(store, "iks");
    await pickTheme(store, "dark");
    await signOut(store);
    expect(themeOf(store)).toBe("dark"); // the settings stay on the device
    await signIn(store, "ada");
    expect(themeOf(store)).toBe("type-writer");
    expect(server.entries("iks")["shell.preferences"].value).toEqual({ theme: "dark" });
  });

  it("falls back to defaults for a value it does not understand", async () => {
    server.entries("iks")["shell.preferences"] = {
      value: { theme: "neon" },
      updatedAt: "2026-01-01T00:00:00Z",
    };
    const store = await openPage(memoryPreferences({ "shell.preferences": { theme: "dark" } }));
    await signIn(store, "iks");
    expect(themeOf(store)).toBe("iron-gall-old");
  });
});

describe("between browsers signed in to one account", () => {
  /** Two browsers in step, both on the dark theme. */
  async function twoBrowsers() {
    server.user = "iks";
    const storageA = memoryPreferences();
    const a = await openPage(storageA);
    await pickTheme(a, "dark");
    const storageB = memoryPreferences();
    const b = await openPage(storageB);
    expect(themeOf(b)).toBe("dark");
    return { a, b, storageA, storageB };
  }

  it("a reload brings the other's change and uploads nothing back", async () => {
    const { b, storageA } = await twoBrowsers();
    await pickTheme(b, "type-writer");
    const uploads = server.puts().length;
    expect(themeOf(await openPage(storageA))).toBe("type-writer");
    expect(server.puts()).toHaveLength(uploads);
  });

  it("uploads each document once it settles", async () => {
    const { a } = await twoBrowsers();
    const uploads = server.puts().length;
    a.dispatch(themeChanged("iron-gall"));
    a.dispatch(themeChanged("type-writer"));
    a.dispatch(fontSizeChanged("small")); // must not cancel the theme's upload
    await settle();
    expect(server.puts().slice(uploads).map((r) => r.body.key).sort()).toEqual([
      "myxtype.typingPrefs",
      "shell.preferences",
    ]);
    expect(server.entries("iks")["shell.preferences"].value).toEqual({
      theme: "type-writer",
    });
  });

  it("uploads a change made offline at the next load", async () => {
    const { storageA, storageB } = await twoBrowsers();
    server.online = false;
    await pickTheme(await openPage(storageA), "type-writer");
    server.online = true;
    expect(themeOf(await openPage(storageA))).toBe("type-writer");
    expect(themeOf(await openPage(storageB))).toBe("type-writer");
  });

  it("drops an offline change when a later one was made elsewhere", async () => {
    const { b, storageA } = await twoBrowsers();
    server.online = false;
    await pickTheme(await openPage(storageA), "type-writer");
    server.online = true;
    await pickTheme(b, "iron-gall");
    expect(themeOf(await openPage(storageA))).toBe("iron-gall");
    expect(server.entries("iks")["shell.preferences"].value).toEqual({
      theme: "iron-gall",
    });
  });

  it("lets a clock that runs ahead win only once", async () => {
    server.skewMs = 24 * HOUR;
    const { storageA } = await twoBrowsers();
    server.entries("iks")["shell.preferences"] = {
      value: { theme: "type-writer" }, // later, from a browser with a right clock
      updatedAt: new Date(Date.now() - server.skewMs).toISOString(),
    };
    expect(themeOf(await openPage(storageA))).toBe("type-writer");
  });

  it("keeps a change made with a clock that runs behind", async () => {
    const { b, storageB } = await twoBrowsers();
    vi.setSystemTime(Date.now() - HOUR);
    server.skewMs = -HOUR;
    await pickTheme(b, "type-writer");
    expect(themeOf(await openPage(storageB))).toBe("type-writer");
  });
});

describe("taking the account's test settings", () => {
  /** What another browser saved after `change`. */
  async function saveElsewhere(change: (store: AppStore) => void) {
    server.user = "iks";
    const other = await openPage(memoryPreferences());
    change(other);
    await settle();
    server.user = null;
  }

  it("brings a passage that fits them", async () => {
    await saveElsewhere((store) => store.dispatch(wordRangeChosen(25)));
    const store = await openPage(memoryPreferences());
    await signIn(store, "iks");
    expect(textOf(store)?.split(" ")).toHaveLength(25);
  });

  it("keeps the passage when it still fits", async () => {
    await saveElsewhere((store) => store.dispatch(fontSizeChanged("small")));
    const store = await openPage(memoryPreferences());
    const before = textOf(store);
    await signIn(store, "iks");
    expect(store.getState().typingPrefs.appearance.fontSize).toBe("small");
    expect(textOf(store)).toBe(before);
  });

  it("waits for the end of a run", async () => {
    await saveElsewhere((store) => store.dispatch(durationChosen(60)));
    server.user = "iks";
    const store = makeStore(memoryPreferences());
    store.dispatch(sessionStarted());
    void store.dispatch(myxApi.endpoints.getMe.initiate());
    await settle();
    expect(store.getState().typingPrefs.config.duration).toBe(30);

    store.dispatch(sessionFinished(DEFAULT_TYPING_SESSION));
    await settle();
    expect(store.getState().typingPrefs.config.duration).toBe(60);
  });
});
