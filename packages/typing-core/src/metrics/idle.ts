import { PERFORMANCE_THRESHOLDS } from "../defaults";
import type { KeyStroke, PauseType } from "../model/session";

/** A stretch without typing. */
export interface IdleSegment {
  type: PauseType;
  startMs: number;
  endMs: number;
}

/**
 * The idle stretches of a run, from the gaps between its keys. The rules are
 * the pause observer's (idle from PAUSE_THRESHOLD_MS after a key, "afk" once
 * the gap reaches AFK_THRESHOLD_MS, shortcuts are not activity), but read
 * from the key log: the server can verify that by replaying it, which it
 * can't do for the recorded pauseEvent.
 */
export function idleSegments(
  keys: readonly KeyStroke[],
  endMs: number,
): IdleSegment[] {
  const { PAUSE_THRESHOLD_MS, AFK_THRESHOLD_MS } = PERFORMANCE_THRESHOLDS;
  const segments: IdleSegment[] = [];
  let lastMs = 0; // the first key starts the run

  const activityAt = (ms: number) => {
    const gap = ms - lastMs;
    if (gap > PAUSE_THRESHOLD_MS) {
      segments.push({
        type: gap >= AFK_THRESHOLD_MS ? "afk" : "pause",
        startMs: lastMs + PAUSE_THRESHOLD_MS,
        endMs: ms,
      });
    }
    lastMs = ms;
  };

  for (const key of keys) {
    if (key.action !== "shortcut") activityAt(Math.min(key.elapsedMs, endMs));
  }
  activityAt(endMs);
  return segments;
}

/** Total idle time of one type. */
export const idleMsOf = (segments: readonly IdleSegment[], type: PauseType) =>
  segments.reduce(
    (total, s) => (s.type === type ? total + (s.endMs - s.startMs) : total),
    0,
  );

/** Idle time of any type inside [fromMs, toMs]. */
export const idleMsBetween = (
  segments: readonly IdleSegment[],
  fromMs: number,
  toMs: number,
) =>
  segments.reduce(
    (total, s) =>
      total + Math.max(0, Math.min(s.endMs, toMs) - Math.max(s.startMs, fromMs)),
    0,
  );
