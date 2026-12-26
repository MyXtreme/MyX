import type { RunSummary } from "@myx/typing-core";
import { formatPercentOf100, formatShare, formatWhole } from "@myx/utils";

export interface SummaryStat {
  id: keyof RunSummary;
  label: string;
  value: string;
  hint?: string;
}

const ofRun = (percent: number) => formatShare(percent / 100);

/** The run's summary, ready to show in the metrics sheet. */
export const summaryStats = (summary: RunSummary): SummaryStat[] => [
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
