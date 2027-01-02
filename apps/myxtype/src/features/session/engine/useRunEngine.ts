import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import {
  PERFORMANCE_THRESHOLDS,
  completesText,
  findCaret,
  resolveWordKey,
  routeKey,
  type EndReason,
  type TypingActivity,
  type TypingConfiguration,
  type TypingSession,
  type TypingStatus,
} from "@myx/typing-core";
import { useLatestRef } from "@myx/hooks";
import { useInputManager, type InputKeyEvent } from "@myx/input";
import { useRunClock } from "./useRunClock";
import { useSessionRecorder } from "./useSessionRecorder";

/** What a run is typed on, and what its owner does about it. */
export interface RunRules {
  /** Empty while there is none yet. */
  text: string;
  config: TypingConfiguration;
  activity: TypingActivity;
  status: TypingStatus;
  /** Keys belong to something else now, such as an open overlay. */
  away: boolean;
  /** The first letter starts the run. Otherwise its owner does, with `start`. */
  startsOnLetter: boolean;
  /** Gets a key before the text does; returns true if the key was for it. */
  takesKey?: (input: InputKeyEvent) => boolean;
  onStart: () => void;
  /** A key went into the run, this long after its start. */
  onKey?: (key: string, elapsedMs: number) => void;
  /** A timed run has little text left. */
  onTextLow: () => void;
  onFinish: (session: TypingSession) => void;
}

/**
 * Orchestrates a run: routes each key, records it, updates the typed text, and
 * notices when the run is over. What a key means (routeKey), how it is
 * classified (recorder) and when time runs out (run clock) live elsewhere.
 */
export function useRunEngine(rules: RunRules) {
  const { status, config } = rules;
  const [typedText, setTypedText] = useState("");
  const recorder = useSessionRecorder(config);
  const finishing = useRef(false);
  const latest = useLatestRef({ ...rules, typedText });

  /** Starts the clock now, or at a moment that has just passed. */
  const start = useCallback(
    (at?: number) => {
      const { config, activity, onStart } = latest.current;
      recorder.start(config, activity, at);
      finishing.current = false;
      onStart();
    },
    [recorder, latest],
  );

  const finish = useCallback(
    (reason: Exclude<EndReason, "exit" | "force-exit">, typed?: string) => {
      if (finishing.current || !recorder.recording) return;
      finishing.current = true;
      const { text, typedText, onFinish } = latest.current;
      onFinish(recorder.stop(reason, text, typed ?? typedText));
    },
    [recorder, latest],
  );

  const onKey = (input: InputKeyEvent) => {
    const run = latest.current;
    if (run.away || run.text === "") return;
    if (run.takesKey?.(input)) return input.preventDefault();
    if (run.status === "idle" && !run.startsOnLetter) return;
    const { text, typedText, config } = run;
    const intent = routeKey(input, {
      status: run.status,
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
    if (run.status === "idle") {
      // Only a letter starts the run. A space or backspace first does
      // nothing here and keeps its default (Space still presses a button).
      if (wordKey.kind !== "letter" && wordKey.kind !== "extra") return;
      start();
    }
    // During a run every key belongs to the test, ignored ones included.
    input.preventDefault();
    const blocked = recorder.capture(input.key, wordKey, typedText.length);
    run.onKey?.(input.key, Math.round(recorder.elapsedMs()));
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

    if (
      config.completeOn === "timeEnd" &&
      text.length - findCaret(text, next).textIndex <=
        PERFORMANCE_THRESHOLDS.REMAINING_BUFFER_THRESHOLD
    ) {
      run.onTextLow();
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

  return {
    typedText,
    elapsedSeconds,
    getElapsedMs: recorder.elapsedMs,
    start,
  };
}
