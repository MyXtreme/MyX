import { selectOpenRunId } from "../features/history/historySlice";
import { selectRestartKey } from "../features/session/preferences/typingPrefsSlice";
import { RESTART_KEY_LABELS } from "../features/session/restart/restartKey";
import { selectAttempt } from "../features/session/state/sessionSlice";
import { useTypingLifecycle } from "../features/session/state/useTypingLifecycle";
import { useOnScreenKeyboard } from "../features/session/touch/useOnScreenKeyboard";
import { useAppSelector } from "../store/hooks";

/** What the typing screen shows: a past run, the test or its results. */
export function useTypingScreen() {
  const { status, retry, next, restart } = useTypingLifecycle();
  const pastRunId = useAppSelector(selectOpenRunId);
  const keyboard = useOnScreenKeyboard();
  const running = status === "running";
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
    retry,
    next,
    restart,
  };
}
