// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { expect, it } from "vitest";
import { useTestProgress } from "./useTestProgress";

const progressOf = (text: string, caretIndex: number) =>
  renderHook(() =>
    useTestProgress({
      completeOn: "textEnd",
      duration: 30,
      wordRange: 200,
      elapsedSeconds: 0,
      caretIndex,
      text,
    }),
  ).result.current;

it("measures the chosen words, not the text loaded so far", () => {
  const chunk = "word ".repeat(60);
  const caret = 50 * 5; // 50 words in
  const before = progressOf(chunk, caret);
  const after = progressOf(chunk + chunk, caret); // more words arrive
  expect(before.fraction).toBe(50 / 200);
  expect(before.count).toMatchObject({ current: 50, total: 200 });
  expect(after).toEqual(before);
});

it("moves within a word, and ends full", () => {
  const text = "word ".repeat(200).trimEnd();
  const inside = progressOf(text, 12).fraction;
  expect(inside).toBeGreaterThan(progressOf(text, 10).fraction);
  expect(inside).toBeLessThan(progressOf(text, 15).fraction);
  expect(progressOf(text, text.length).fraction).toBe(1);
});
