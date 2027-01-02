/**
 * @myx/typing-core: the MyXtype domain, free of any UI framework.
 *
 * - model/      session, events and configuration types
 * - text/       practice text generation and word boundaries
 * - recording/  turns key presses into a session record
 * - metrics/    the run's summary: AUTHORITATIVE, mirrored by the API (Go)
 * - insights/   client-only view data: graph, replay, rhythm, mistakes
 *
 * Details beyond the summary are computed by the API only.
 */

// Model
export * from "./model";
export {
  PERFORMANCE_THRESHOLDS,
  RHYTHM_THRESHOLDS,
  CHARS_PER_WORD,
  DEFAULT_TYPING_CONFIG,
  DEFAULT_TYPING_SESSION,
  TEST_LENGTHS,
  createEmptySession,
} from "./defaults";

// Text
export { generateText, type TextOptions } from "./text/generateText";
export { findWordEnds, countWordsCompleted, wordsPassed } from "./text/wordBoundaries";
export {
  alignWords,
  findCaret,
  textWords,
  typedWords,
  type AlignedCaret,
  type AlignedChar,
  type TextWord,
  type WordAlignment,
} from "./text/alignWords";

// Recording
export {
  createSessionRecorder,
  type SessionRecorder,
} from "./recording/createSessionRecorder";
export type { PauseObserverCallbacks } from "./recording/createPauseObserver";
export {
  classifyKeystroke,
  initialStreakState,
  type ClassifyResult,
  type MistakeStreakState,
} from "./recording/classifyKeystroke";

export {
  resolveWordKey,
  completesText,
  MAX_EXTRAS_PER_WORD,
  type SkippedLetter,
  type WordKey,
} from "./recording/wordInput";
export {
  routeKey,
  type KeyContext,
  type KeyIntent,
  type KeyPress,
} from "./recording/routeKey";

// Metrics (authoritative)
export {
  validateSession,
  type FinishedSession,
  type SessionCheck,
  type SessionProblem,
} from "./metrics/validateSession";
export {
  computeSummary,
  summarizeSession,
  type RunSummary,
} from "./metrics/summary";
export { idleSegments, type IdleSegment } from "./metrics/idle";
export { toSamples, finalSample, type SpeedSample } from "./metrics/samples";
export type { AccuracyMode } from "./metrics/speedFormulas";

// Insights (client view)
export {
  analyzeSession,
  type MistakeInsight,
  type SpeedInsight,
  type TypingAnalysis,
} from "./insights/analyzeSession";
export {
  SPEED_METRICS,
  SPEED_METRIC_IDS,
  DEFAULT_RESULTS_CONFIGURATION,
  type ActiveSpeedMetrics,
  type ResultsConfiguration,
  type SpeedMetricDef,
  type SpeedMetricId,
  type SpeedMetricsConfig,
  type SpeedPoint,
  type SpeedScope,
  type SpeedWindows,
} from "./insights/speedSeries";
export {
  describeCharacters,
  type CharState,
  type CharStatus,
} from "./insights/characterStates";
export {
  buildMistakeBreakdown,
  countUnits,
  dominantType,
  type MistakeBreakdown,
  type MistakeTally,
} from "./insights/mistakeBreakdown";
export {
  analyzeReplay,
  type ReplayAnalysis,
  type ReplayFrame,
} from "./insights/replay";
export {
  buildTimelineIndex,
  sliceForChar,
  type TimelineIndex,
  type TimelineSlice,
} from "./insights/timeline";
export {
  analyzeRhythm,
  RHYTHM_TYPES,
  type RhythmAnalysis,
  type RhythmSegment,
  type RhythmType,
} from "./insights/rhythm";
