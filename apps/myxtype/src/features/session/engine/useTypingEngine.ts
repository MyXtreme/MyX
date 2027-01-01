import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import {
  PERFORMANCE_THRESHOLDS,
  alignWords,
  completesText,
  resolveWordKey,
  routeKey,
  type EndReason,
} from "@myx/typing-core";
import { useLatestRef } from "@myx/hooks";
import { useInputManager, type InputKeyEvent } from "@myx/input";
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
import { useRunClock } from "./useRunClock";
import { useSessionRecorder } from "./useSessionRecorder";
import { useSessionText } from "./useSessionText";

/**
 * Orchestrates a run: routes each key, records it, updates the typed text,
 * and starts or finishes the session. What a key means (routeKey), how it is
 * classified (recorder) and when time runs out (run clock) live elsewhere.
 */
export function useTypingEngine() {
  const dispatch = useAppDispatch();
  const { status, restart } = useTypingLifecycle();
  const config = useAppSelector(selectTypingConfig);
  const activity = useAppSelector(selectActivity);
  const shellOverlayOpen = useAppSelector(selectOverlayOpen);
  const leaderboardOpen = useAppSelector(selectLeaderboardOpen);
  const overlayOpen = shellOverlayOpen || leaderboardOpen;
  const restartKey = useAppSelector(selectRestartKey);
  const text = useSessionText();
  const [typedText, setTypedText] = useState("");
  const recorder = useSessionRecorder(config);
  const finishing = useRef(false);
  const latest = useLatestRef({
    status,
    config,
    activity,
    text,
    typedText,
    overlayOpen,
  });

  const start = useCallback(() => {
    const { config, activity } = latest.current;
    recorder.start(config, activity);
    finishing.current = false;
    dispatch(sessionStarted());
  }, [recorder, latest, dispatch]);

  const finish = useCallback(
    (reason: Exclude<EndReason, "exit" | "force-exit">, typed?: string) => {
      if (finishing.current || !recorder.recording) return;
      finishing.current = true;
      const { text, typedText } = latest.current;
      const session = recorder.stop(reason, text, typed ?? typedText);
      dispatch(sessionFinished(session));
    },
    [recorder, latest, dispatch],
  );

  const onKey = (input: InputKeyEvent) => {
    const { status, config, text, typedText, overlayOpen } = latest.current;
    // Keys pressed in an overlay belong to it, not to the test.
    if (overlayOpen) return;
    // The passage is still on its way: there is nothing to type yet.
    if (text === "") return;
    // Only while running: at any other time Tab moves the focus, Enter
    // presses a button and Escape closes things.
    if (status === "running" && isRestartPress(input, restartKey)) {
      input.preventDefault();
      return restart();
    }
    const intent = routeKey(input, {
      status,
      config,
      recording: recorder.recording,
      elapsedMs: recorder.elapsedMs(),
    });
    if (intent === "ignore") return;
    if (intent === "otherKey") {
      return recorder.countOtherKey(input.key, typedText.length);
    }
    if (intent === "timeUp") return finish("timeEnd");

    const wordKey = resolveWordKey(text, typedText, input.key);
    if (status === "idle") {
      // Only a letter starts the run. A space or backspace first does
      // nothing here and keeps its default (Space still presses a button).
      if (wordKey.kind !== "letter" && wordKey.kind !== "extra") return;
      start();
    }
    // During a run every key belongs to the test, ignored ones included.
    input.preventDefault();
    const blocked = recorder.capture(input.key, wordKey, typedText.length);
    if (blocked) return;

    const next =
      wordKey.kind === "delete" ? typedText.slice(0, -1) : typedText + input.key;
    setTypedText(next);
    if (
      config.completeOn === "textEnd" &&
      wordKey.kind !== "delete" &&
      (completesText(text, next) || (wordKey.kind === "space" && wordKey.lastWord))
    ) {
      finish("textEnd", next);
    }

    const remaining = text.length - alignWords(text, next).caret.textIndex;
    if (
      config.completeOn === "timeEnd" &&
      remaining <= PERFORMANCE_THRESHOLDS.REMAINING_BUFFER_THRESHOLD
    ) {
      dispatch(extendText());
    }
  };
  // An on-screen keyboard can deliver a whole word in one event. Each key
  // needs the text the one before it left, so each is rendered on its own.
  useInputManager({
    onInputReceive: (input) => flushSync(() => onKey(input)),
  });

  const elapsedSeconds = useRunClock({
    running: status === "running",
    getElapsedMs: recorder.elapsedMs,
    timeLimitMs: config.completeOn === "timeEnd" ? config.duration * 1000 : null,
    onTimeUp: () => finish("timeEnd"),
  });

  return { text, typedText, elapsedSeconds, getElapsedMs: recorder.elapsedMs };
}
