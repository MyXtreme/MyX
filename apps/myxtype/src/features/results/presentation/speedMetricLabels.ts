import type { SpeedMetricId } from "@myx/typing-core";

export type SpeedMetricGroup = "primary" | "momentary";

export interface SpeedMetricDisplay {
  group: SpeedMetricGroup;
  label: string;
  /** Lowercase, for tight spots like the legend. */
  shortLabel: string;
}

/** How each speed metric is named and grouped in the UI. */
export const SPEED_METRIC_DISPLAY: Record<SpeedMetricId, SpeedMetricDisplay> = {
  wpm: { group: "primary", label: "WPM", shortLabel: "wpm" },
  rawWpm: { group: "primary", label: "Raw WPM", shortLabel: "wpm raw" },
  strictWpm: { group: "primary", label: "Strict WPM", shortLabel: "wpm strict" },
  rollingWpm: {
    group: "momentary",
    label: "Rolling WPM",
    shortLabel: "wpm rolling",
  },
  burstWpm: { group: "momentary", label: "Burst WPM", shortLabel: "wpm burst" },
};
