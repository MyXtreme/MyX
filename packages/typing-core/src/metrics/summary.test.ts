/** The same cases as summary_test.go in services/core: keep them in step. */
import { describe, expect, it } from "vitest";
import type { KeyAction, KeyStroke } from "../model/session";
import { consistencyOf } from "./consistency";
import { idleSegments } from "./idle";
import { ORIGIN_SAMPLE, type SpeedSample } from "./samples";
import { computeSummary } from "./summary";

const keyAt = (elapsedMs: number, action: KeyAction = "insert"): KeyStroke => ({
  timestamp: 0,
  elapsedMs,
  key: "a",
  cursorIndex: 0,
  textIndex: 0,
  action,
  correct: null,
});

/** One sample per [elapsedMs, typedChars, textChars], all text correct. */
const samplesOf = (...rows: [number, number, number][]): SpeedSample[] => [
  ORIGIN_SAMPLE,
  ...rows.map(([elapsedMs, typedChars, textChars]) => ({
    ...ORIGIN_SAMPLE,
    elapsedMs,
    typedChars,
    textChars,
    correctChars: textChars,
  })),
];

describe("idleSegments", () => {
  it.each<[string, KeyStroke[], number, ReturnType<typeof idleSegments>]>([
    ["a gap of exactly 400 ms is typing", [keyAt(0), keyAt(400)], 400, []],
    [
      "a longer gap is a pause from 400 ms on",
      [keyAt(0), keyAt(1999)],
      1999,
      [{ type: "pause", startMs: 400, endMs: 1999 }],
    ],
    [
      "a gap of 2000 ms is afk",
      [keyAt(0), keyAt(2000)],
      2000,
      [{ type: "afk", startMs: 400, endMs: 2000 }],
    ],
    [
      "silence before the end counts",
      [keyAt(0), keyAt(100)],
      1000,
      [{ type: "pause", startMs: 500, endMs: 1000 }],
    ],
    [
      "a shortcut does not end a pause, an ignored key does",
      [keyAt(0), keyAt(300, "shortcut"), keyAt(700), keyAt(900, "ignore")],
      1300,
      [{ type: "pause", startMs: 400, endMs: 700 }],
    ],
    [
      "nothing runs past the end",
      [keyAt(0), keyAt(1200)],
      1000,
      [{ type: "pause", startMs: 400, endMs: 1000 }],
    ],
  ])("%s", (_, keys, endMs, expected) => {
    expect(idleSegments(keys, endMs)).toEqual(expected);
  });
});

describe("consistencyOf", () => {
  it("is 100 for an even speed and falls with the spread", () => {
    expect(consistencyOf(samplesOf([1000, 5, 5], [2000, 10, 10]), [])).toBe(100);
    // Raw speeds 60 and 180: mean 120, standard deviation 60.
    expect(consistencyOf(samplesOf([1000, 5, 5], [2000, 20, 20]), [])).toBe(50);
  });

  it("does not fall when a mistake is corrected", () => {
    // The second second types 5 keys but deletes 3 characters.
    expect(consistencyOf(samplesOf([1000, 5, 5], [2000, 10, 7]), [])).toBe(100);
  });

  it("leaves out a whole pause, its first 400 ms included", () => {
    // A 1400 ms gap (1400-2800) leaves 600 ms of typing for 3 keys.
    const idle = [{ type: "pause" as const, startMs: 1800, endMs: 2800 }];
    expect(consistencyOf(samplesOf([1000, 5, 5], [3000, 8, 8]), idle)).toBe(100);
  });

  it("is null when fewer than two intervals can be measured", () => {
    expect(consistencyOf(samplesOf([1000, 5, 5]), [])).toBeNull();
    // The second interval is short, the third almost all idle.
    const idle = [{ type: "pause" as const, startMs: 1900, endMs: 2400 }];
    expect(
      consistencyOf(samplesOf([1000, 5, 5], [1400, 7, 7], [2400, 8, 8]), idle),
    ).toBeNull();
  });
});

describe("computeSummary", () => {
  it("gives every percentage on a 0..100 scale", () => {
    const idle = idleSegments([keyAt(0), keyAt(1400), keyAt(5400)], 10000);
    // Idle: 1000 ms paused, then 3600 + 4200 ms away.
    expect(computeSummary(samplesOf([10000, 50, 50]), idle)).toEqual({
      wpm: 60,
      rawWpm: 60,
      accuracy: 100,
      consistency: null,
      pausedPercent: 10,
      afkPercent: 78,
    });
  });
});
