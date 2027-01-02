import {
  summarizeSession,
  type FinishedSession,
} from "@myx/typing-core";
import recorded from "../../../../../packages/typing-core/test/fixtures/typos-uncorrected.session.json";
import type { TypingRun } from "../../store/api";

/** A recorded run: 43 characters at 76 WPM with typos left in. */
export function finishedSession(
  id: string,
  endTimestamp = Date.parse("2026-01-01T12:00:00Z"),
): FinishedSession {
  const session = structuredClone(recorded) as unknown as FinishedSession;
  const length = session.header.endTimestamp - session.header.startTimestamp;
  Object.assign(session.header, {
    id,
    endTimestamp,
    startTimestamp: endTimestamp - length,
  });
  return session;
}

/** What the server answers for it. */
export function storedRun(
  session: FinishedSession,
  changes: Partial<TypingRun> = {},
): TypingRun {
  const { header } = session;
  return {
    id: header.id,
    finishedAt: new Date(header.endTimestamp).toISOString(),
    mode: {
      activity: "measure",
      completeOn: "textEnd",
      amount: header.configuration.wordRange,
      difficulty: header.configuration.difficulty,
    },
    source: null,
    race: null,
    verdict: "accepted",
    personalBest: false,
    metrics: {
      schemaVersion: 1,
      summary: summarizeSession(session),
      details: {
        durationMs: 6300,
        strictWpm: 70,
        burstWpm: 91,
        strictAccuracy: 93,
        errors: 3,
        corrected: 0,
        uncorrected: 3,
        mistakesByType: { incorrect: 3 },
        backspaces: 0,
        pauseCount: 0,
      },
    },
    ...changes,
  };
}
