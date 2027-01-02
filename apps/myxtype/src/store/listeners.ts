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
import { selectInRoom } from "../features/race/room/roomSlice";
import { leaveRoom } from "../features/race/room/roomThunks";
import {
  activityChanged,
  sessionFinished,
  sessionReset,
  sessionStarted,
} from "../features/session/state/sessionSlice";
import {
  customLengthChanged,
  difficultyChanged,
  durationChosen,
  wordRangeChosen,
} from "../features/session/preferences/typingPrefsSlice";
import {
  needsNewPassage,
  regenerateText,
} from "../features/session/state/textThunks";
import { resultViewReset } from "../features/results/state/resultViewSlice";
import { startSubmissionListeners } from "../features/submission/submissionListeners";
import { typingApi } from "./api";
import type { AppDispatch, RootState } from "./store";

/**
 * The cross-slice flow, in one place: slices stay unaware of each other.
 * - typing starts → the chrome fades (focused layout)
 * - the run ends or resets → chrome back, the result view starts fresh
 * - the activity or settings change before typing, by hand or from the
 *   account → a passage that fits them
 * - the user signs in or out before a race, or its ticket gets old → a new
 *   passage
 *   (none of this in a live race room, which brings its own: roomThunks.ts)
 * - a past run opens → its card takes the screen, over an unfinished test
 * - the user signs out → their past run closes
 * - they delete their account → that too, and they leave a live race room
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
    if (session.status !== "running" || selectInRoom(api.getState())) return;
    api.dispatch(
      sessionReset({ keepText: false, configuration: typingPrefs.config }),
    );
  },
});

startListening({
  matcher: isAnyOf(
    myxApi.endpoints.signOut.matchFulfilled,
    myxApi.endpoints.deleteMe.matchFulfilled,
  ),
  effect: (_action, api) => {
    api.dispatch(runClosed());
  },
});

// A live race room knows the user by the name of the account.
startListening({
  matcher: myxApi.endpoints.deleteMe.matchFulfilled,
  effect: (_action, api) => {
    if (selectInRoom(api.getState())) api.dispatch(leaveRoom());
  },
});

startSubmissionListeners(startListening);

startListening({
  matcher: isAnyOf(
    activityChanged,
    durationChosen,
    wordRangeChosen,
    customLengthChanged,
    difficultyChanged,
    preferencesHydrated,
  ),
  effect: (_action, api) => {
    const current = api.getState();
    if (current.session.status !== "idle" || selectInRoom(current)) return;
    if (!needsNewPassage(api.getOriginalState(), current)) return;
    api.dispatch(regenerateText());
  },
});

/** A race of the user's own that waits for its first key. */
const isRaceWaiting = (state: RootState) =>
  state.session.activity === "compete" &&
  state.session.status === "idle" &&
  !selectInRoom(state);

// Signed in or out while a race waits: now it can rank, or no longer does.
startListening({
  matcher: isAnyOf(
    myxApi.endpoints.getMe.matchFulfilled,
    myxApi.endpoints.signOut.matchFulfilled,
    myxApi.endpoints.deleteMe.matchFulfilled,
  ),
  effect: (action, api) => {
    const state = api.getState();
    if (!isRaceWaiting(state) || state.session.passageOnItsWay) return;
    const signedIn =
      myxApi.endpoints.getMe.matchFulfilled(action) && action.payload !== null;
    if (signedIn !== (state.session.ticket !== null)) {
      api.dispatch(regenerateText());
    }
  },
});

// A ticket that waited too long would come back too late to rank.
startListening({
  matcher: typingApi.endpoints.createTicket.matchFulfilled,
  effect: async ({ payload }, api) => {
    api.cancelActiveListeners();
    await api.delay(payload.startWithinSeconds * 1000);
    const state = api.getState();
    if (isRaceWaiting(state) && state.session.ticket?.id === payload.id) {
      api.dispatch(regenerateText());
    }
  },
});
