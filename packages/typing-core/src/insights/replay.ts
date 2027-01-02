import type { KeyAction, TypingSession } from "../model/session";
import { caretIn, textWords } from "../text/alignWords";

export interface ReplayFrame {
  elapsedMs: number;
  /** Caret in the raw input. */
  cursorIndex: number;
  /** Caret in the text: the character it sits before. */
  caretTextIndex: number;
  key: string;
  action: KeyAction;
  text: string;
}

export interface ReplayAnalysis {
  frames: ReplayFrame[];
}

/**
 * The text as it stood after every key, for the replay player. It follows the
 * caret from key to key: aligning the whole text again for each one would freeze
 * the screen for seconds after a long run.
 */
export function analyzeReplay(session: TypingSession): ReplayAnalysis {
  const passage = session.body.text ?? "";
  const words = textWords(passage);
  const frames: ReplayFrame[] = [];
  let text = "";
  /** Where in it each typed word starts; the last one is in progress. */
  const starts = [0];

  for (const { elapsedMs, key, action } of session.body.keyEvent) {
    // Blocked, ignored and shortcut keys never changed the text. The others
    // change it at its end.
    if (action === "insert") {
      text += key;
      if (key === " ") starts.push(text.length);
    } else if (action === "delete") {
      const afterSpace = starts.length > 1 && starts.at(-1) === text.length;
      if (afterSpace) starts.pop();
      text = text.slice(0, -1);
    } else {
      continue;
    }

    const wordIndex = starts.length - 1;
    const letters = text.length - starts[wordIndex];
    frames.push({
      elapsedMs,
      caretTextIndex: caretIn(words, passage.length, wordIndex, letters).textIndex,
      cursorIndex: text.length,
      key,
      action,
      text,
    });
  }

  return { frames };
}
