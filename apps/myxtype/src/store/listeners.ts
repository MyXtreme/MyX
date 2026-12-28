import { createListenerMiddleware, isAnyOf } from "@reduxjs/toolkit";
import {
  accountClosed,
  layoutModeChanged,
  myxApi,
  preferencesHydrated,
} from "@myx/shell";
import {
  runClosed,
  runOpened,
} from "../features/history/historySlice";
import {
  sessionFinished,
  sessionReset,
  sessionStarted,
} from "../features/session/state/sessionSlice";
import {
  difficultyChanged,
  durationChosen,
  wordRangeChosen,
} from "../features/session/preferences/typingPrefsSlice";
import {
  regenerateText,
  textConfigChanged,
} from "../features/session/state/textThunks";
import { resultViewReset } from "../features/results/state/resultViewSlice";
import { startSubmissionListeners } from "../features/submission/submissionListeners";
import type { AppDispatch, RootState } from "./store";

/**
 * The cross-slice flow, in one place: slices stay unaware of each other.
 * - typing starts → the chrome fades (focused layout)
 * - the run ends or resets → chrome back, the result view starts fresh
 * - settings change before typing, by hand or from the account → a passage
 *   that fits them
 * - a past run opens → its card takes the screen, over an unfinished test
 * - the user signs out → their past run closes
 * - finished runs are uploaded (submissionListeners.ts)
 */
export const listeners = createListenerMiddleware();
const startListening = listeners.startListening.withTypes<
  RootState,
  AppDispatch
>();
export type AppStartListening = typeof startListening;

startListening({
  actionCreator: sessionStarted,
  effect: (_action, api) => {
    api.dispatch(layoutModeChanged("focused"));
  },
});

startListening({
  matcher: isAnyOf(sessionFinished, sessionReset),
  effect: (_action, api) => {
    api.dispatch(layoutModeChanged("normal"));
    api.dispatch(resultViewReset());
  },
});

startListening({
  matcher: isAnyOf(runOpened, runClosed),
  effect: (action, api) => {
    api.dispatch(resultViewReset());
    if (!runOpened.match(action)) return;
    api.dispatch(accountClosed());
    // The test leaves the screen, and an unfinished run has no result.
    const { session, typingPrefs } = api.getState();
    if (session.status !== "running") return;
    api.dispatch(
      sessionReset({ keepText: false, configuration: typingPrefs.config }),
    );
  },
});

startListening({
  matcher: myxApi.endpoints.signOut.matchFulfilled,
  effect: (_action, api) => {
    api.dispatch(runClosed());
  },
});

startSubmissionListeners(startListening);

startListening({
  matcher: isAnyOf(
    durationChosen,
    wordRangeChosen,
    difficultyChanged,
    preferencesHydrated,
  ),
  effect: (_action, api) => {
    const current = api.getState();
    const previous = api.getOriginalState();
    if (current.session.status !== "idle") return;
    if (!textConfigChanged(previous.typingPrefs.config, current.typingPrefs.config)) {
      return;
    }
    api.dispatch(regenerateText());
  },
});
