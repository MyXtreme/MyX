import { PERFORMANCE_THRESHOLDS } from "../defaults";
import type { TypingCounters, TypingSession } from "../model/session";

/** The counters at a moment. */
export interface SpeedSample extends TypingCounters {
  elapsedMs: number;
}

export const ORIGIN_SAMPLE: SpeedSample = {
  elapsedMs: 0,
  typedChars: 0,
  errorChars: 0,
  backspaces: 0,
  otherKeys: 0,
  textChars: 0,
  correctChars: 0,
};

/**
 * The timeline as samples every metric is measured between. Starts at the
 * origin; ticks closer than MIN_POINT_GAP_MS replace the previous one, and a
 * time-end test never runs past its duration.
 */
export function toSamples(session: TypingSession): SpeedSample[] {
  const { timeLine } = session.body;
  const samples: SpeedSample[] = [ORIGIN_SAMPLE];

  for (const tick of timeLine) {
    const sample: SpeedSample = {
      elapsedMs: tick.elapsedTimeMs,
      typedChars: tick.typedChars,
      errorChars: tick.errorChars,
      backspaces: tick.backspaces,
      otherKeys: tick.otherKeys,
      textChars: tick.textChars,
      correctChars: tick.correctChars,
    };

    const last = samples[samples.length - 1];
    if (
      samples.length > 1 &&
      sample.elapsedMs - last.elapsedMs < PERFORMANCE_THRESHOLDS.MIN_POINT_GAP_MS
    ) {
      samples[samples.length - 1] = sample;
    } else {
      samples.push(sample);
    }
  }

  const { reason, configuration } = session.header;
  const final = samples[samples.length - 1];
  if (reason === "timeEnd" && samples.length > 1) {
    final.elapsedMs = Math.min(final.elapsedMs, configuration.duration * 1000);
  }
  return samples;
}

export const finalSample = (samples: readonly SpeedSample[]) =>
  samples[samples.length - 1];
