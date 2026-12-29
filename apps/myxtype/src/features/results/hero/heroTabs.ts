import type { RunSummary } from "@myx/typing-core";
import { formatToStringIfEmptyFill } from "@myx/utils";
import type { ResultView } from "../state/resultViewSlice";

/** Shared by the hero tabs and the canvas panel they control. */
export const CANVAS_PANEL_ID = "rc-canvas";

export const HERO_TAB_IDS: Record<ResultView, string> = {
  graph: "rc-tab-speed",
  inspect: "rc-tab-accuracy",
};

export interface HeroTab {
  view: ResultView;
  label: string;
  title: string; // accessible name
  value: (summary: RunSummary) => { number: string; unit?: string };
}

/** Each headline number owns one canvas view: speed → graph, accuracy → passage. */
export const HERO_TABS: readonly HeroTab[] = [
  {
    view: "graph",
    label: "WPM",
    title: "Words per minute: show the speed graph",
    value: (summary) => ({
      number: formatToStringIfEmptyFill(summary.wpm),
    }),
  },
  {
    view: "inspect",
    label: "ACC",
    title: "Accuracy: show the annotated passage",
    value: (summary) => ({
      number: formatToStringIfEmptyFill(summary.accuracy),
      unit: "%",
    }),
  },
];
