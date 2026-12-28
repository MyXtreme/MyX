import { selectOpenRunId } from "../features/history/historySlice";
import { selectRestartKey } from "../features/session/preferences/typingPrefsSlice";
import { RESTART_KEY_LABELS } from "../features/session/restart/restartKey";
import { selectAttempt } from "../features/session/state/sessionSlice";
import { useTypingLifecycle } from "../features/session/state/useTypingLifecycle";
import { useAppSelector } from "../store/hooks";

/** What the typing screen shows: a past run, the test or its results. */
export function useTypingScreen() {
  const { status, retry, next, restart } = useTypingLifecycle();
  const pastRunId = useAppSelector(selectOpenRunId);
  return {
    pastRunId,
    showTest: pastRunId === null && status !== "finished",
    showResults: pastRunId === null && status === "finished",
    running: status === "running",
    attempt: useAppSelector(selectAttempt),
    restartKeyLabel: RESTART_KEY_LABELS[useAppSelector(selectRestartKey)],
    retry,
    next,
    restart,
  };
}
