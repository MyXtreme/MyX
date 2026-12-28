import type { RunSummary } from "@myx/typing-core";
import {
  formatDuration,
  formatPercentOf100,
  formatShare,
  formatWhole,
} from "@myx/utils";
import type { TypingRun } from "../../../store/api";

export type RunDetails = TypingRun["metrics"]["details"];

export interface MetricRow {
  id: string;
  label: string;
  value: string;
  hint?: string;
}

const ofRun = (percent: number) => formatShare(percent / 100);

/** The run's summary, ready to show in the metrics sheet. */
export const summaryRows = (summary: RunSummary): MetricRow[] => [
  {
    id: "wpm",
    label: "WPM",
    value: formatWhole(summary.wpm),
    hint: "correct characters / 5, per minute",
  },
  {
    id: "rawWpm",
    label: "Raw WPM",
    value: formatWhole(summary.rawWpm),
    hint: "everything you typed, mistakes included",
  },
  {
    id: "accuracy",
    label: "Accuracy",
    value: formatPercentOf100(summary.accuracy),
    hint: "share of the text that is correct",
  },
  {
    id: "consistency",
    label: "Consistency",
    value:
      summary.consistency === null
        ? "–"
        : formatPercentOf100(summary.consistency),
    hint: "how even your speed was while typing, pauses left out",
  },
  {
    id: "pausedPercent",
    label: "Paused",
    value: ofRun(summary.pausedPercent),
    hint: "share of the test spent in short pauses",
  },
  {
    id: "afkPercent",
    label: "AFK",
    value: ofRun(summary.afkPercent),
    hint: "share of the test spent away from the keyboard",
  },
];

/**
 * The server's details, under "More". The mistake types are left out: the
 * card's sidebar already breaks them down.
 */
export const detailRows = (details: RunDetails): MetricRow[] => [
  {
    id: "durationMs",
    label: "Duration",
    value: formatDuration(details.durationMs),
    hint: "the time every speed is measured over",
  },
  {
    id: "burstWpm",
    label: "Burst WPM",
    value: formatWhole(details.burstWpm),
    hint: "your fastest 3 seconds, mistakes included",
  },
  {
    id: "strictWpm",
    label: "Strict WPM",
    value: formatWhole(details.strictWpm),
    hint: "WPM with every mistake counted, corrected ones too",
  },
  {
    id: "strictAccuracy",
    label: "Strict accuracy",
    value: formatPercentOf100(details.strictAccuracy),
    hint: "share of the keys you got right the first time",
  },
  {
    id: "corrected",
    label: "Errors fixed",
    value: String(details.corrected),
  },
  {
    id: "uncorrected",
    label: "Errors left",
    value: String(details.uncorrected),
  },
  { id: "backspaces", label: "Backspaces", value: String(details.backspaces) },
  {
    id: "pauseCount",
    label: "Pauses",
    value: String(details.pauseCount),
    hint: "times you stopped typing for 0.4 s or more",
  },
];
