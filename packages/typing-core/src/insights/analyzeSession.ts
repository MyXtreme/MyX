import type { Mistake } from "../model/session";
import { idleSegments } from "../metrics/idle";
import { finalSample, toSamples } from "../metrics/samples";
import { computeSummary, type RunSummary } from "../metrics/summary";
import type { FinishedSession } from "../metrics/validateSession";
import { describeCharacters, type CharState } from "./characterStates";
import {
  buildMistakeBreakdown,
  type MistakeBreakdown,
} from "./mistakeBreakdown";
import { analyzeReplay, type ReplayAnalysis } from "./replay";
import { analyzeRhythm, type RhythmAnalysis } from "./rhythm";
import {
  buildSpeedSeries,
  type ActiveSpeedMetrics,
  type ResultsConfiguration,
  type SpeedPoint,
} from "./speedSeries";
import { buildTimelineIndex, type TimelineIndex } from "./timeline";
import { detectTranspositions } from "./transpositions";

export interface SpeedInsight {
  visible: ActiveSpeedMetrics; // the user's chosen 1-3 lines
  series: SpeedPoint[]; // every line at every sample
}

export interface MistakeInsight {
  /** Every mistake in time order, with transpositions recognised. */
  events: Mistake[];
  breakdown: MistakeBreakdown;
  characterStates: CharState[];
  /** Tests that end on the text show what was never reached. */
  showUntypedCharacters: boolean;
}

/**
 * Everything the result card shows. Only `summary` is authoritative (the API
 * recomputes it); the rest is view data, never stored and never sent.
 */
export interface TypingAnalysis {
  summary: RunSummary;
  speed: SpeedInsight;
  mistakes: MistakeInsight;
  replay: ReplayAnalysis;
  timeline: TimelineIndex;
  rhythm: RhythmAnalysis;
}

/** The result card's view of a run: its summary plus the view insights. */
export function analyzeSession(
  session: FinishedSession,
  config: ResultsConfiguration,
): TypingAnalysis {
  const { header, body } = session;
  const samples = toSamples(session);
  const idle = idleSegments(body.keyEvent, finalSample(samples).elapsedMs);
  const mistakes = detectTranspositions(body.mistakeEvent);
  const series = buildSpeedSeries(samples, config.speed.windows);
  const timeline = buildTimelineIndex(
    series.map((point) => point.t),
    body.keyEvent,
    mistakes,
    body.text.length,
  );

  return {
    summary: computeSummary(samples, idle),
    speed: { visible: config.speed.visible, series },
    mistakes: {
      events: mistakes,
      breakdown: buildMistakeBreakdown(mistakes),
      characterStates: describeCharacters(body.text, body.typed, mistakes),
      showUntypedCharacters: header.configuration.completeOn === "textEnd",
    },
    replay: analyzeReplay(session),
    timeline,
    rhythm: analyzeRhythm(idle, timeline),
  };
}
