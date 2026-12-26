import { ORIGIN_SAMPLE, type SpeedSample } from "../metrics/samples";
import { wpmBetween, type AccuracyMode } from "../metrics/speedFormulas";

/** The lines the speed graph can plot. Display only: never stored. */

export type SpeedScope =
  | "cumulative" // from the start up to now
  | "rolling" // over the last `rollingWindowSec`
  | "peak"; // the best `burstWindowSec` stretch so far

export interface SpeedMetricDef {
  accuracy: AccuracyMode;
  scope: SpeedScope;
}

/** Every speed metric the graph knows, in legend order. */
export const SPEED_METRICS = {
  wpm: { accuracy: "standard", scope: "cumulative" },
  rawWpm: { accuracy: "raw", scope: "cumulative" },
  strictWpm: { accuracy: "strict", scope: "cumulative" },
  rollingWpm: { accuracy: "standard", scope: "rolling" },
  burstWpm: { accuracy: "raw", scope: "peak" },
} as const satisfies Record<string, SpeedMetricDef>;

export type SpeedMetricId = keyof typeof SPEED_METRICS;
export const SPEED_METRIC_IDS = Object.keys(SPEED_METRICS) as SpeedMetricId[];

export type ActiveSpeedMetrics =
  | readonly [SpeedMetricId]
  | readonly [SpeedMetricId, SpeedMetricId]
  | readonly [SpeedMetricId, SpeedMetricId, SpeedMetricId];

export interface SpeedWindows {
  rollingWindowSec: number;
  burstWindowSec: number;
}

export interface SpeedMetricsConfig<
  T extends ActiveSpeedMetrics = ActiveSpeedMetrics,
> {
  /** The plotted lines, in order. */
  visible: T;
  windows: SpeedWindows;
}

export const DEFAULT_SPEED_METRICS_CONFIG: SpeedMetricsConfig = {
  visible: ["wpm", "rawWpm"],
  windows: { rollingWindowSec: 5, burstWindowSec: 3 },
} as const satisfies SpeedMetricsConfig;

/** Results settings: today only the graph's speed lines. */
export interface ResultsConfiguration {
  speed: SpeedMetricsConfig;
}

export const DEFAULT_RESULTS_CONFIGURATION: ResultsConfiguration = {
  speed: DEFAULT_SPEED_METRICS_CONFIG,
};

export type SpeedValues<K extends SpeedMetricId = SpeedMetricId> = Record<
  K,
  number
>;
export type SpeedPoint<K extends SpeedMetricId = SpeedMetricId> = {
  t: number;
} & SpeedValues<K>;

/** The sample nearest `targetMs` among those before `beforeIndex`. */
function nearestEarlierSample(
  samples: readonly SpeedSample[],
  beforeIndex: number,
  targetMs: number,
): SpeedSample {
  const maxIndex = beforeIndex - 1;
  if (targetMs <= 0) return samples[0];

  let low = 0;
  let high = maxIndex;
  while (low < high) {
    const mid = (low + high + 1) >>> 1;
    if (samples[mid].elapsedMs <= targetMs) low = mid;
    else high = mid - 1;
  }
  const next = samples[low + 1];
  const useNext =
    low < maxIndex &&
    next.elapsedMs - targetMs < targetMs - samples[low].elapsedMs;
  return useNext ? next : samples[low];
}

/** Every line at every sample, whichever ones are displayed. */
export function buildSpeedSeries(
  samples: readonly SpeedSample[],
  windows: SpeedWindows,
): SpeedPoint[] {
  const rollingMs = windows.rollingWindowSec * 1000;
  const burstMs = windows.burstWindowSec * 1000;
  const best: Partial<SpeedValues> = {};
  const series: SpeedPoint[] = [];

  for (let i = 1; i < samples.length; i++) {
    const to = samples[i];
    // Every id is assigned below, so the point is complete when the loop ends.
    const point = { t: to.elapsedMs / 1000 } as SpeedPoint;

    for (const id of SPEED_METRIC_IDS) {
      const { accuracy, scope }: SpeedMetricDef = SPEED_METRICS[id];
      const since = (windowMs: number) =>
        nearestEarlierSample(samples, i, to.elapsedMs - windowMs);
      switch (scope) {
        case "cumulative":
          point[id] = wpmBetween(accuracy, ORIGIN_SAMPLE, to);
          break;
        case "rolling":
          point[id] = wpmBetween(accuracy, since(rollingMs), to);
          break;
        case "peak":
          best[id] = Math.max(
            best[id] ?? 0,
            wpmBetween(accuracy, since(burstMs), to),
          );
          point[id] = best[id];
          break;
      }
    }
    series.push(point);
  }
  return series;
}
