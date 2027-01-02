import { textWords, typedWords } from "@myx/typing-core";

/** CSS module class for each character of the live test. */
export type CharClassKey =
  | "correctChar"
  | "incorrectChar"
  | "missedChar"
  | "extraChar"
  | "idleChar";

/** A word of the live text, and what the user made of it. */
export interface LiveWord {
  /** The text index of its first letter. */
  start: number;
  letters: string;
  /** Up to the next word; empty after the last one. */
  gap: string;
  /** null before the user gets there. */
  typed: string | null;
  /** A space ended it: letters it doesn't have were skipped. */
  passed: boolean;
}

/**
 * The live text word by word. All of a word is plain values, so one that no key
 * has touched compares as equal and isn't drawn again.
 */
export function liveWords(text: string, typed: string): LiveWord[] {
  const words = textWords(text);
  const inputs = typedWords(typed);
  return words.map(({ start, end }, i) => ({
    start,
    letters: text.slice(start, end),
    gap: text.slice(end, words[i + 1]?.start ?? text.length),
    typed: inputs[i] ?? null,
    passed: i < inputs.length - 1,
  }));
}

export type TextToken =
  /** A character of the text, at its text index. */
  | { kind: "text"; index: number; char: string; classNameKey: CharClassKey }
  /** A letter typed past its word's end, drawn after the word. */
  | { kind: "extra"; key: string; char: string };

/** The characters of a word: its letters, extras after them, then the gap. */
export function wordTokens({
  start,
  letters,
  gap,
  typed,
  passed,
}: LiveWord): TextToken[] {
  const input = typed ?? "";
  const classOf = (char: string, i: number): CharClassKey => {
    if (i < input.length) return input[i] === char ? "correctChar" : "incorrectChar";
    return passed ? "missedChar" : "idleChar";
  };
  return [
    ...Array.from(letters, (char, i) => ({
      kind: "text" as const,
      index: start + i,
      char,
      classNameKey: classOf(char, i),
    })),
    ...Array.from(input.slice(letters.length), (char, n) => ({
      kind: "extra" as const,
      key: `+${n}`,
      char,
    })),
    ...Array.from(gap, (char, i) => ({
      kind: "text" as const,
      index: start + letters.length + i,
      char,
      classNameKey: passed ? ("correctChar" as const) : ("idleChar" as const),
    })),
  ];
}
