import { useMediaQuery } from "@myx/hooks";
import { selectOpenRunId } from "../features/history/historySlice";
import { selectRestartKey } from "../features/session/preferences/typingPrefsSlice";
import { RESTART_KEY_LABELS } from "../features/session/restart/restartKey";
import { selectAttempt } from "../features/session/state/sessionSlice";
import { useTypingLifecycle } from "../features/session/state/useTypingLifecycle";
import { useAppSelector } from "../store/hooks";

/** Touch is the main input: a phone or a tablet. */
const TOUCH_DEVICE = "(pointer: coarse)";

/** What the typing screen shows: a past run, the test or its results. */
export function useTypingScreen() {
  const { status, retry, next, restart } = useTypingLifecycle();
  const pastRunId = useAppSelector(selectOpenRunId);
  const touchDevice = useMediaQuery(TOUCH_DEVICE);
  return {
    pastRunId,
    showTest: pastRunId === null && status !== "finished",
    showResults: pastRunId === null && status === "finished",
    running: status === "running",
    touchDevice,
    attempt: useAppSelector(selectAttempt),
    restartKeyLabel: RESTART_KEY_LABELS[useAppSelector(selectRestartKey)],
    retry,
    next,
    restart,
  };
}
