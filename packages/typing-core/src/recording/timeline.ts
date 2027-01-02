import { PERFORMANCE_THRESHOLDS } from "../defaults";
import type { TimeLineSnapshot } from "../model/session";
import type { RecordingContext } from "./recordingContext";

export type Timeline = ReturnType<typeof createTimeline>;

/**
 * Snapshots the shared counters every LOOP_TICK_INTERVAL_MS while running,
 * timed by the shared clock.
 */
export function createTimeline(context: RecordingContext) {
  let snapshots: TimeLineSnapshot[] = [];
  let lastElapsedMs = 0;
  let intervalID: ReturnType<typeof setInterval> | null = null;

  const snapshotAt = (elapsedMs: number): TimeLineSnapshot => {
    const agoMs = context.clock.elapsedMs() - elapsedMs;
    const snapshot: TimeLineSnapshot = {
      timeStamp: Math.round(context.clock.wallNow() - agoMs),
      elapsedTimeMs: Math.round(elapsedMs),
      deltaTimeMs: elapsedMs - lastElapsedMs,
      ...context.counters,
    };
    lastElapsedMs = elapsedMs;
    snapshots.push(snapshot);
    return snapshot;
  };
  const tick = () => snapshotAt(context.clock.elapsedMs());

  const stop = () => {
    if (intervalID !== null) clearInterval(intervalID);
    intervalID = null;
  };

  /**
   * Starts a fresh timeline; call once the clock has started. A clock that
   * started a while ago gets the snapshots it missed: nothing was typed yet.
   */
  const start = () => {
    stop();
    snapshots = [];
    lastElapsedMs = 0;
    const startedAgoMs = context.clock.elapsedMs();
    for (
      let at = PERFORMANCE_THRESHOLDS.LOOP_TICK_INTERVAL_MS;
      at <= startedAgoMs;
      at += PERFORMANCE_THRESHOLDS.LOOP_TICK_INTERVAL_MS
    ) {
      snapshotAt(at);
    }
    intervalID = setInterval(tick, PERFORMANCE_THRESHOLDS.LOOP_TICK_INTERVAL_MS);
  };

  return { start, tick, stop, snapshots: () => snapshots };
}
