import { useEffect, useMemo, useState, type CSSProperties } from "react";
import {
  findCaret,
  type TypingConfiguration,
  type TypingStatus,
} from "@myx/typing-core";
import { useAppSelector } from "../../../store/hooks";
import { selectTypingAppearance } from "../preferences/typingPrefsSlice";
import { useTestProgress } from "../progress/useTestProgress";
import { FONT_LINE_HEIGHTS } from "./fontSizes";
import { liveWords } from "./textTokens";
import { useAutoScroll } from "./useAutoScroll";
import { useCaretPosition } from "./useCaretPosition";
import { useFontSize } from "./useFontSize";

/** No key for this long and the caret starts blinking. */
const REST_AFTER_MS = 500;

/** A run as its engine describes it. */
export interface LiveRun {
  text: string;
  typedText: string;
  config: TypingConfiguration;
  status: TypingStatus;
  elapsedSeconds: number;
  getElapsedMs: () => number;
}

/** Everything the text of a run shows, from the run's current state. */
export function useTextView({
  text,
  typedText,
  config,
  status,
  elapsedSeconds,
  getElapsedMs,
}: LiveRun) {
  const appearance = useAppSelector(selectTypingAppearance);
  const { fontSize } = useFontSize();

  const words = useMemo(() => liveWords(text, typedText), [text, typedText]);
  const caret = useMemo(() => findCaret(text, typedText), [text, typedText]);
  const { scrolledLines, setSpan, getSpan } = useAutoScroll(
    caret.textIndex,
    caret.extras,
  );
  // What moves the text on screen without a key: the caret and the start
  // cue measure again when it changes.
  const layoutKey = `${appearance.visibleLines}:${fontSize}`;
  const caretRef = useCaretPosition({
    getAnchor: () => getSpan(caret.textIndex),
    moveKey: `${caret.textIndex}:${caret.extras}:${layoutKey}`,
    textKey: text,
    motion: appearance.caretMotion,
  });
  const progress = useTestProgress({
    completeOn: config.completeOn,
    duration: config.duration,
    wordRange: config.wordRange,
    elapsedSeconds,
    caretIndex: caret.textIndex,
    text,
  });

  const idle = status === "idle" && typedText.length === 0;
  const textStyle = {
    "--visible-lines": appearance.visibleLines,
    "--test-line-height": FONT_LINE_HEIGHTS[fontSize],
  } as CSSProperties;

  // The caret rests once no key has moved it for a moment.
  const [lastTyped, setLastTyped] = useState(typedText);
  const [resting, setResting] = useState(true);
  if (typedText !== lastTyped) {
    setLastTyped(typedText);
    setResting(false);
  }
  useEffect(() => {
    if (resting) return;
    const timer = window.setTimeout(() => setResting(true), REST_AFTER_MS);
    return () => window.clearTimeout(timer);
  }, [resting, typedText]);

  return {
    text,
    words,
    scrolledLines,
    setSpan,
    getSpan,
    caretRef,
    caretMotion: appearance.caretMotion,
    textStyle,
    layoutKey,
    startLineCue: appearance.startLineCue,
    progress,
    progressStyle: appearance.progress,
    running: status === "running",
    getElapsedMs,
    // Blinks whenever it rests: a moving caret never flickers, a still
    // one never fades into the text around it.
    caretBlinks: idle || resting,
    idle,
  };
}

export type TextViewModel = ReturnType<typeof useTextView>;
