import { selectIsImmersive } from "@myx/shell";
import { selectOpenRunId } from "../features/history/historySlice";
import { useTypingLifecycle } from "../features/session/state/useTypingLifecycle";
import { useAppSelector } from "../store/hooks";

/** What the typing screen shows: a past run, the test or its results. */
export function useTypingScreen() {
  const { status, retry, next } = useTypingLifecycle();
  const pastRunId = useAppSelector(selectOpenRunId);
  return {
    pastRunId,
    showTest: pastRunId === null && status !== "finished",
    showResults: pastRunId === null && status === "finished",
    immersive: useAppSelector(selectIsImmersive),
    retry,
    next,
  };
}
