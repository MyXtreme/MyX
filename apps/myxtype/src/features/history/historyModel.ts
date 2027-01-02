import { formatPercentOf100, formatWhole } from "@myx/utils";
import type { TypingMode, TypingRun } from "../../store/api";
import {
  DIFFICULTY_LABELS,
  MEASURE,
  activityLabel,
} from "../activities/activities";

/** How long and with which modifiers: "30 s · numbers". */
export const lengthLabel = ({
  completeOn,
  amount,
  difficulty,
}: Omit<TypingMode, "activity">): string =>
  [
    completeOn === "timeEnd" ? `${amount} s` : `${amount} words`,
    ...MEASURE.difficulty
      .filter((key) => difficulty[key])
      .map((key) => DIFFICULTY_LABELS[key].toLowerCase()),
  ].join(" · ");

const ORDINALS = new Intl.PluralRules("en", { type: "ordinal" });
const ORDINAL_ENDINGS: Partial<Record<Intl.LDMLPluralRule, string>> = {
  one: "st",
  two: "nd",
  few: "rd",
};

/** "2nd of 4". */
export const placingLabel = ({ place, players }: NonNullable<TypingRun["race"]>) =>
  `${place}${ORDINAL_ENDINGS[ORDINALS.select(place)] ?? "th"} of ${players}`;

/**
 * What was typed, in a few words: "race · 30 s · numbers", or after a live
 * race on a quote "race · 2nd of 4 · Walden".
 */
export const runLabel = ({
  mode: { activity, ...mode },
  race,
  source,
}: Pick<TypingRun, "mode" | "race" | "source">): string =>
  [
    activity !== MEASURE.id && activityLabel(activity).toLowerCase(),
    // Nobody to beat is no placing.
    race && race.players > 1 && placingLabel(race),
    source ? source.title : lengthLabel(mode),
  ]
    .filter(Boolean)
    .join(" · ");

/** As the interface: English, whatever the browser's language is. */
const LOCALE = "en-GB";

const timeOf = (date: Date) =>
  date.toLocaleTimeString(LOCALE, { hour: "2-digit", minute: "2-digit" });

const dateOf = (date: Date) =>
  date.toLocaleDateString(LOCALE, {
    day: "numeric",
    month: "short",
    year: "numeric",
  });

/** When a run ended, in the reader's own time zone. */
export const finishedLabel = (finishedAt: string) => {
  const date = new Date(finishedAt);
  return `${dateOf(date)}, ${timeOf(date)}`;
};

function dayLabel(date: Date, now: Date): string {
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (date.toDateString() === now.toDateString()) return "Today";
  if (date.toDateString() === yesterday.toDateString()) return "Yesterday";
  return dateOf(date);
}

export interface HistoryRow {
  id: string;
  wpm: string;
  accuracy: string;
  mode: string;
  time: string;
  personalBest: boolean;
  flagged: boolean;
}

export interface HistoryDay {
  label: string;
  rows: HistoryRow[];
}

/** The runs as rows under their day; they come newest first. */
export function historyDays(
  runs: readonly TypingRun[],
  now: Date,
): HistoryDay[] {
  const days: HistoryDay[] = [];
  for (const run of runs) {
    const finished = new Date(run.finishedAt);
    const label = dayLabel(finished, now);
    if (days.at(-1)?.label !== label) days.push({ label, rows: [] });
    days.at(-1)!.rows.push({
      id: run.id,
      wpm: formatWhole(run.metrics.summary.wpm),
      accuracy: formatPercentOf100(run.metrics.summary.accuracy),
      mode: runLabel(run),
      time: timeOf(finished),
      personalBest: run.personalBest,
      flagged: run.verdict === "flagged",
    });
  }
  return days;
}
