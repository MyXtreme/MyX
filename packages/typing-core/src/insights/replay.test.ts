import { describe, expect, it } from "vitest";
import { DEFAULT_TYPING_SESSION } from "../defaults";
import type { KeyStroke, TypingSession } from "../model/session";
import { resolveWordKey } from "../recording/wordInput";
import { findCaret } from "../text/alignWords";
import { analyzeReplay } from "./replay";

const TEXT = "the quick brown fox jumps over the lazy dog";

/** The same numbers on every run, so that a failure can be repeated. */
function numbers(seed: number) {
  let state = seed;
  return (below: number) => {
    state = (state * 48271) % 2147483647;
    return state % below;
  };
}

/** Somebody who types the text with mistakes, early spaces and corrections. */
function carelessRun(seed: number, length: number): TypingSession {
  const next = numbers(seed);
  const keyEvent: KeyStroke[] = [];
  let typed = "";
  for (let i = 0; i < length; i++) {
    const dice = next(10);
    const right = TEXT[findCaret(TEXT, typed).textIndex] ?? "x";
    const key = dice < 6 ? right : dice < 8 ? "Backspace" : dice < 9 ? " " : "x";
    const { kind } = resolveWordKey(TEXT, typed, key);
    const cursorIndex = typed.length;
    if (kind === "delete") typed = typed.slice(0, -1);
    else if (kind !== "ignore") typed += key;
    keyEvent.push({
      timestamp: i,
      elapsedMs: i * 100,
      key,
      cursorIndex,
      textIndex: -1,
      action: kind === "delete" ? "delete" : kind === "ignore" ? "ignore" : "insert",
      correct: null,
    });
  }
  const { header, body } = DEFAULT_TYPING_SESSION;
  return { header, body: { ...body, text: TEXT, typed, keyEvent } };
}

describe("analyzeReplay", () => {
  it("has the text and the caret of every key, whatever was typed", () => {
    for (let seed = 1; seed <= 40; seed++) {
      const session = carelessRun(seed, 200);
      const { frames } = analyzeReplay(session);
      expect(frames.at(-1)?.text).toBe(session.body.typed);
      for (const { text, caretTextIndex, cursorIndex } of frames) {
        expect({ text, caretTextIndex }).toEqual({
          text,
          caretTextIndex: findCaret(TEXT, text).textIndex,
        });
        expect(cursorIndex).toBe(text.length);
      }
    }
  });
});
