import { bisectRight, identity } from "@myx/utils";

/** Index just past each word and its trailing whitespace. */
export function findWordEnds(text: string): number[] {
  const pattern = /\S+\s*/g;
  const ends: number[] = [];
  while (pattern.exec(text) !== null) ends.push(pattern.lastIndex);
  return ends;
}

/** Words fully passed once the cursor is at `cursor`. */
export function countWordsCompleted(
  wordEnds: readonly number[],
  cursor: number,
): number {
  return bisectRight(wordEnds, cursor, identity);
}

/** The same with the word at the cursor counted in part: 2.5 is half the third. */
export function wordsPassed(
  wordEnds: readonly number[],
  cursor: number,
): number {
  const completed = countWordsCompleted(wordEnds, cursor);
  if (completed === wordEnds.length) return completed;
  const start = completed === 0 ? 0 : wordEnds[completed - 1];
  return completed + (cursor - start) / (wordEnds[completed] - start);
}
