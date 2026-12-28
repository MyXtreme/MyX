import { consistencyOf } from "./consistency";
import { idleMsOf, idleSegments, type IdleSegment } from "./idle";
import {
  finalSample,
  ORIGIN_SAMPLE,
  toSamples,
  type SpeedSample,
} from "./samples";
import { accuracyBetween, wpmBetween } from "./speedFormulas";
import type { FinishedSession } from "./validateSession";

/**
 * The numbers that describe a run. The client shows them at once and the
 * API recomputes exactly the same ones from the uploaded session. Further
 * details are computed by the API only; graph and replay data by the client
 * only (see insights/).
 *
 * Every percentage is on a 0..100 scale.
 */
export interface RunSummary {
  wpm: number;
  rawWpm: number;
  accuracy: number;
  /** null when the run is too short to tell. */
  consistency: number | null;
  /** Share of the run spent in short pauses. */
  pausedPercent: number;
  /** Share of the run spent away from the keyboard. */
  afkPercent: number;
}

export function computeSummary(
  samples: readonly SpeedSample[],
  idle: readonly IdleSegment[],
): RunSummary {
  const final = finalSample(samples);
  const percentOfRun = (ms: number) =>
    final.elapsedMs > 0 ? (ms / final.elapsedMs) * 100 : 0;

  return {
    wpm: wpmBetween("standard", ORIGIN_SAMPLE, final),
    rawWpm: wpmBetween("raw", ORIGIN_SAMPLE, final),
    accuracy: accuracyBetween("standard", ORIGIN_SAMPLE, final) * 100,
    consistency: consistencyOf(samples, idle),
    pausedPercent: percentOfRun(idleMsOf(idle, "pause")),
    afkPercent: percentOfRun(idleMsOf(idle, "afk")),
  };
}

/** The summary of a finished session, straight from its record. */
export function summarizeSession(session: FinishedSession): RunSummary {
  const samples = toSamples(session);
  const idle = idleSegments(
    session.body.keyEvent,
    finalSample(samples).elapsedMs,
  );
  return computeSummary(samples, idle);
}
