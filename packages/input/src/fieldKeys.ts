/**
 * What the key field holds before anything is typed. A backspace in an empty
 * field reports nothing, so there is always something to delete. Not letters
 * (the keyboard would complete them as a word) and not spaces (two of them
 * turn into a full stop).
 */
export const FIELD_SEED = "-".repeat(32);

/** Phone keyboards write typographic characters; the tests use plain ones. */
const PLAIN: Record<string, string> = {
  "\u2018": "'",
  "\u2019": "'",
  "\u201c": '"',
  "\u201d": '"',
  "\u00a0": " ",
};

/**
 * The keys that turn one text into the next, typed at its end. On-screen
 * keyboards change text and often name no key; a suggestion or a correction
 * replaces several characters at once.
 */
export function fieldKeys(previous: string, next: string): string[] {
  const before = [...previous];
  const after = [...next];
  let kept = 0;
  while (kept < before.length && before[kept] === after[kept]) kept += 1;
  const removed = before.slice(kept);
  const added = after.slice(kept).map((character) => PLAIN[character] ?? character);
  // Two quick spaces, which the keyboard made into a full stop.
  if (removed.join("") === " " && added.join("") === ". ") return [" "];
  return [...removed.map(() => "Backspace"), ...added];
}
