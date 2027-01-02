/**
 * Word-based alignment of what was typed against the text.
 *
 * `typed` is the raw input: letters and the spaces the user pressed. A space
 * always ends the word being typed, so typed word N lines up with text word
 * N whatever happened inside it:
 *   - letters past a word's end are extras, shown after the word;
 *   - letters a space skipped are missed;
 *   - the separator after a word counts as typed once its space is pressed.
 * Every index here is a text index; extras hang off their word's last letter.
 */

/** A word of the text: its letters are [start, end). */
export interface TextWord {
  start: number;
  end: number;
}

export interface AlignedChar {
  expected: string;
  /** What stands at this position, null when nothing does. */
  typed: string | null;
  /** Skipped by a space before it was reached. */
  missed: boolean;
  /** Letters typed past the word's end; only on a word's last letter. */
  extras: string;
}

export interface AlignedCaret {
  /** Text index the caret sits before. */
  textIndex: number;
  /** Extras typed in the current word: the caret sits after them. */
  extras: number;
  /** Index of the word being typed. */
  wordIndex: number;
}

export interface WordAlignment {
  chars: AlignedChar[];
  caret: AlignedCaret;
}

const WORD = /\S+/g;

/** The text's words, in order. */
export function textWords(text: string): TextWord[] {
  const words: TextWord[] = [];
  for (const match of text.matchAll(WORD)) {
    words.push({ start: match.index, end: match.index + match[0].length });
  }
  return words;
}

/** The raw input split into typed words; the last one is in progress. */
export const typedWords = (typed: string): string[] => typed.split(" ");

export function alignWords(text: string, typed: string): WordAlignment {
  const words = textWords(text);
  const chars: AlignedChar[] = Array.from(text, (expected) => ({
    expected,
    typed: null,
    missed: false,
    extras: "",
  }));
  const inputs = typedWords(typed);
  const last = Math.min(inputs.length, words.length) - 1;

  for (let w = 0; w <= last; w++) {
    const { start, end } = words[w];
    const input = inputs[w];
    const committed = w < inputs.length - 1;
    const length = end - start;

    for (let i = 0; i < length; i++) {
      const char = chars[start + i];
      if (i < input.length) char.typed = input[i];
      else if (committed) char.missed = true;
    }
    if (input.length > length && length > 0) {
      chars[end - 1].extras = input.slice(length);
    }
    if (committed) {
      // The separator up to the next word was passed with one space.
      const next = words[w + 1]?.start ?? end + 1;
      for (let s = end; s < Math.min(next, text.length); s++) {
        chars[s].typed = s === end ? " " : chars[s].expected;
      }
    }
  }

  return { chars, caret: caretOf(words, inputs, text.length) };
}

/** The caret alone, for a long text that is typed key by key. */
export const findCaret = (text: string, typed: string): AlignedCaret =>
  caretOf(textWords(text), typedWords(typed), text.length);

const caretOf = (
  words: readonly TextWord[],
  inputs: readonly string[],
  textLength: number,
) => {
  const wordIndex = inputs.length - 1;
  return caretIn(words, textLength, wordIndex, inputs[wordIndex].length);
};

/** The caret after so many letters of a word, for whoever counts them along. */
export function caretIn(
  words: readonly TextWord[],
  textLength: number,
  wordIndex: number,
  letters: number,
): AlignedCaret {
  if (words.length === 0) return { textIndex: 0, extras: 0, wordIndex: 0 };
  if (wordIndex >= words.length) {
    return { textIndex: textLength, extras: 0, wordIndex: words.length - 1 };
  }
  const { start, end } = words[wordIndex];
  const length = end - start;
  return letters < length
    ? { textIndex: start + letters, extras: 0, wordIndex }
    : { textIndex: end, extras: letters - length, wordIndex };
}
