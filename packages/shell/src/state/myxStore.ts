import type { Middleware } from "@reduxjs/toolkit";
import type { PreferenceKey } from "../api/myxApi";
import {
  localStoragePreferences,
  type PreferenceStorage,
} from "./preferenceStorage";
import { DEFAULT_ACCOUNT_STATE } from "./accountSlice";
import { createPreferenceSync, type PreferenceDocument } from "./preferenceSync";
import { SHELL_PREFERENCES_KEY, sanitizePreferences } from "./preferencesSlice";
import { DEFAULT_SETTINGS_STATE } from "./settingsSlice";
import { shellReducer, type ShellRootState, type ShellState } from "./shellReducer";

/**
 * A top-level app slice kept between visits and synced with the account. Its
 * reducer takes the account's copy from `preferencesHydrated`.
 */
export interface PersistedSlice {
  /** Storage key; the API contract lists them all. */
  key: PreferenceKey;
  /** The reducer key in the app's store. */
  reducerKey: string;
  /** Turns whatever storage held into a valid slice value (or defaults). */
  sanitize: (saved: unknown) => unknown;
}

export interface MyxStoreOptions {
  persisted?: PersistedSlice[];
  /** Defaults to localStorage under the "myx" namespace. */
  storage?: PreferenceStorage;
  /** Large state (event logs) the dev-only checks should not walk. */
  uncheckedPaths?: string[];
}

/**
 * What every MyX store is built from: the shell reducer, the state restored
 * from storage, a middleware that saves persisted slices when they change,
 * one that syncs them with the account, and options for the dev-only checks.
 * The app passes them to configureStore next to its own slices.
 */
export function myxStoreParts({
  persisted = [],
  storage = localStoragePreferences("myx"),
  uncheckedPaths = [],
}: MyxStoreOptions = {}) {
  const watched: PreferenceDocument[] = [
    {
      key: SHELL_PREFERENCES_KEY,
      select: (state) => state.shell.preferences,
    },
    ...persisted.map(({ key, reducerKey }) => ({
      key,
      select: (state: ShellRootState) =>
        (state as unknown as Record<string, unknown>)[reducerKey],
    })),
  ];

  const shell: ShellState = {
    layout: { mode: "normal" },
    preferences: sanitizePreferences(storage.load(SHELL_PREFERENCES_KEY)),
    settings: DEFAULT_SETTINGS_STATE,
    account: DEFAULT_ACCOUNT_STATE,
  };
  const preloadedState: Record<string, unknown> = {
    shell,
    ...Object.fromEntries(
      persisted.map(({ key, reducerKey, sanitize }) => [
        reducerKey,
        sanitize(storage.load(key)),
      ]),
    ),
  };

  const persistMiddleware: Middleware<object, ShellRootState> =
    (api) => (next) => (action) => {
      const before = api.getState();
      const result = next(action);
      const after = api.getState();
      for (const { key, select } of watched) {
        const value = select(after);
        if (value !== select(before)) storage.save(key, value);
      }
      return result;
    };

  return {
    reducers: { shell: shellReducer },
    preloadedState,
    persistMiddleware,
    syncMiddleware: createPreferenceSync(watched, storage),
    checks: {
      immutableCheck: { ignoredPaths: uncheckedPaths },
      serializableCheck: { ignoredPaths: uncheckedPaths },
    },
  };
}
