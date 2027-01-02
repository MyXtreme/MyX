import { selectOverlayOpen } from "@myx/shell";
import { useAppDispatch, useAppSelector } from "../../../store/hooks";
import { selectLeaderboardOpen } from "../../race/leaderboardSlice";
import { selectRestartKey, selectTypingConfig } from "../preferences/typingPrefsSlice";
import { isRestartPress } from "../restart/restartKey";
import {
  selectActivity,
  sessionFinished,
  sessionStarted,
} from "../state/sessionSlice";
import { extendText } from "../state/textThunks";
import { useTypingLifecycle } from "../state/useTypingLifecycle";
import { useRunEngine } from "./useRunEngine";
import { useSessionText } from "./useSessionText";

/**
 * A test of the user's own: with the settings they chose, from the first letter
 * on, and dropped for a new one with the restart key.
 */
export function useTypingEngine() {
  const dispatch = useAppDispatch();
  const { status, restart } = useTypingLifecycle();
  const config = useAppSelector(selectTypingConfig);
  const activity = useAppSelector(selectActivity);
  const shellOverlayOpen = useAppSelector(selectOverlayOpen);
  const leaderboardOpen = useAppSelector(selectLeaderboardOpen);
  const restartKey = useAppSelector(selectRestartKey);
  const text = useSessionText();

  const engine = useRunEngine({
    text,
    config,
    activity,
    status,
    away: shellOverlayOpen || leaderboardOpen,
    startsOnLetter: true,
    // Only while running: at any other time Tab moves the focus, Enter
    // presses a button and Escape closes things.
    takesKey: (input) => {
      if (status !== "running" || !isRestartPress(input, restartKey)) return false;
      restart();
      return true;
    },
    onStart: () => dispatch(sessionStarted()),
    onTextLow: () => dispatch(extendText()),
    onFinish: (session) => dispatch(sessionFinished(session)),
  });

  return { ...engine, text, config, status };
}
