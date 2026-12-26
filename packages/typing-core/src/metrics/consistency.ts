import { moments } from "@myx/utils";
import { idleMsBetween, type IdleSegment } from "./idle";
import type { SpeedSample } from "./samples";
import { typedBetween, wordsPerMinute } from "./speedFormulas";

// Intervals shorter than this say nothing about typing rhythm.
const MIN_INTERVAL_MS = 500;
// Nor does an interval that was almost all idle.
const MIN_ACTIVE_MS = 250;

/**
 * How even the typing was while typing, 0..100 (100 = perfectly steady):
 * the spread of the raw speed from one sample to the next. Raw speed, so
 * fixing a mistake doesn't lower it; idle time is left out, because pauses
 * have their own figures. null when the run is too short to tell.
 */
export function consistencyOf(
  samples: readonly SpeedSample[],
  idle: readonly IdleSegment[],
): number | null {
  const speeds: number[] = [];
  for (let i = 1; i < samples.length; i++) {
    const from = samples[i - 1];
    const to = samples[i];
    const intervalMs = to.elapsedMs - from.elapsedMs;
    if (intervalMs < MIN_INTERVAL_MS) continue;
    const activeMs =
      intervalMs - idleMsBetween(idle, from.elapsedMs, to.elapsedMs);
    if (activeMs < MIN_ACTIVE_MS) continue;
    speeds.push(wordsPerMinute(typedBetween(from, to), activeMs));
  }

  const { count, mean, variance } = moments(speeds);
  if (count < 2 || mean <= 0) return null;
  return Math.max(0, 100 * (1 - Math.sqrt(variance) / mean));
}
