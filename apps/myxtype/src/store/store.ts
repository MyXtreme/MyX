import type { ThunkAction, UnknownAction } from "@reduxjs/toolkit";
import { createMyxStore, type PreferenceStorage } from "@myx/shell";
import { historySlice } from "../features/history/historySlice";
import { leaderboardSlice } from "../features/race/leaderboardSlice";
import { roomSlice } from "../features/race/room/roomSlice";
import { resultViewSlice } from "../features/results/state/resultViewSlice";
import { sessionSlice } from "../features/session/state/sessionSlice";
import {
  TYPING_PREFS_KEY,
  sanitizeTypingPrefs,
  typingPrefsSlice,
} from "../features/session/preferences/typingPrefsSlice";
import {
  TYPING_DEVICE_KEY,
  sanitizeTypingDevice,
  typingDeviceSlice,
} from "../features/session/touch/typingDeviceSlice";
import { listeners } from "./listeners";

/**
 * Builds the MyXtype store: the shell's part comes from createMyxStore, so
 * only MyXtype's slices are listed here. Tests pass in-memory storage.
 */
export function makeStore(storage?: PreferenceStorage) {
  return createMyxStore({
    storage,
    reducers: {
      [sessionSlice.name]: sessionSlice.reducer,
      [typingPrefsSlice.name]: typingPrefsSlice.reducer,
      [typingDeviceSlice.name]: typingDeviceSlice.reducer,
      [resultViewSlice.name]: resultViewSlice.reducer,
      [historySlice.name]: historySlice.reducer,
      [leaderboardSlice.name]: leaderboardSlice.reducer,
      [roomSlice.name]: roomSlice.reducer,
    },
    persisted: [
      {
        key: TYPING_PREFS_KEY,
        reducerKey: typingPrefsSlice.name,
        sanitize: sanitizeTypingPrefs,
      },
    ],
    deviceOnly: [
      {
        key: TYPING_DEVICE_KEY,
        reducerKey: typingDeviceSlice.name,
        sanitize: sanitizeTypingDevice,
      },
    ],
    // The finished session's event log is large; dev checks skip it.
    uncheckedPaths: ["session.session"],
    ignoredActions: ["session/sessionFinished"],
    prepend: [listeners.middleware],
  });
}

export type AppStore = ReturnType<typeof makeStore>;
export type RootState = ReturnType<AppStore["getState"]>;
export type AppDispatch = AppStore["dispatch"];
export type AppThunk<R = void> = ThunkAction<R, RootState, unknown, UnknownAction>;
