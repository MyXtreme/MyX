import { selectOpenRunId } from "../features/history/historySlice";
import { selectRestartKey } from "../features/session/preferences/typingPrefsSlice";
import { RESTART_KEY_LABELS } from "../features/session/restart/restartKey";
import { leaderboardOpened } from "../features/race/leaderboardSlice";
import { selectActivity, selectAttempt } from "../features/session/state/sessionSlice";
import { useTypingLifecycle } from "../features/session/state/useTypingLifecycle";
import { useOnScreenKeyboard } from "../features/session/touch/useOnScreenKeyboard";
import { useAppDispatch, useAppSelector } from "../store/hooks";

/** What the typing screen shows: a past run, the test or its results. */
export function useTypingScreen() {
  const { status, retry, next, restart } = useTypingLifecycle();
  const pastRunId = useAppSelector(selectOpenRunId);
  const keyboard = useOnScreenKeyboard();
  const dispatch = useAppDispatch();
  const running = status === "running";
  const racing = useAppSelector(selectActivity) === "compete";
  return {
    pastRunId,
    showTest: pastRunId === null && status !== "finished",
    showResults: pastRunId === null && status === "finished",
    running,
    phone: keyboard.phone,
    showTouchTyping: keyboard.enabled,
    showTouchHint: keyboard.suggested && !running,
    attempt: useAppSelector(selectAttempt),
    restartKeyLabel: RESTART_KEY_LABELS[useAppSelector(selectRestartKey)],
    showRaceBar: racing && !running,
    /** A race's passage counts once, so there is no retry. */
    retry: racing ? undefined : retry,
    openLeaderboard: racing ? () => dispatch(leaderboardOpened()) : undefined,
    next,
    restart,
  };
}
