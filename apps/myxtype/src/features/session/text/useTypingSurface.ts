import { useEffect, useMemo, useState, type CSSProperties } from "react";
import { useAppSelector } from "../../../store/hooks";
import { useTypingEngine } from "../engine/useTypingEngine";
import {
  selectTypingAppearance,
  selectTypingConfig,
} from "../preferences/typingPrefsSlice";
import { useTestProgress } from "../progress/useTestProgress";
import { selectStatus } from "../state/sessionSlice";
import { FONT_LINE_HEIGHTS } from "./fontSizes";
import { generateTextTokens } from "./textTokens";
import { useAutoScroll } from "./useAutoScroll";
import { useCaretPosition } from "./useCaretPosition";
import { useFontSize } from "./useFontSize";

/** No key for this long and the caret starts blinking. */
const REST_AFTER_MS = 500;

/** Everything the live test text shows, from the engine's current state. */
export function useTypingSurface() {
  const status = useAppSelector(selectStatus);
  const config = useAppSelector(selectTypingConfig);
  const appearance = useAppSelector(selectTypingAppearance);
  const { fontSize } = useFontSize();
  const { text, typedText, elapsedSeconds, getElapsedMs } = useTypingEngine();

  const { tokens, caret } = useMemo(
    () => generateTextTokens(text, typedText),
    [text, typedText],
  );
  const { scrolledLines, setSpanRef, getSpan } = useAutoScroll(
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
    tokens,
    scrolledLines,
    setSpanRef,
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
