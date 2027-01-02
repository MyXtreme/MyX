import {
  TEST_LENGTHS,
  type TypingActivity,
  type TypingConfiguration,
} from "@myx/typing-core";
import type { SelectGroup } from "@myx/ui";
import { ACTIVITY_CHOICES, type ActivityDefinition } from "../activities/activities";
import { lengthsToChoose } from "../activities/lengths";
import {
  CARET_MOTIONS,
  FONT_SIZES,
  type CaretMotion,
  type CustomLengths,
  type FontSize,
  type VisibleLines,
} from "../session/preferences/typingPrefsSlice";
import {
  PROGRESS_STYLES,
  type ProgressStyle,
} from "../session/progress/progressStyle";
import {
  RESTART_KEYS,
  RESTART_KEY_LABELS,
  type RestartKey,
} from "../session/restart/restartKey";

const FONT_SIZE_LABELS: Record<FontSize, string> = {
  small: "Small",
  medium: "Medium",
  large: "Large",
  xlarge: "Extra large",
};

const CARET_MOTION_LABELS: Record<CaretMotion, string> = {
  instant: "Instant",
  glide: "Glide",
  flow: "Flow",
};

export const FONT_SIZE_GROUPS: readonly SelectGroup<FontSize>[] = [
  { options: FONT_SIZES.map((size) => ({ value: size, label: FONT_SIZE_LABELS[size] })) },
];

export const CARET_MOTION_GROUPS: readonly SelectGroup<CaretMotion>[] = [
  {
    options: CARET_MOTIONS.map((motion) => ({
      value: motion,
      label: CARET_MOTION_LABELS[motion],
    })),
  },
];

export const VISIBLE_LINE_GROUPS: readonly SelectGroup<VisibleLines>[] = [
  {
    options: [
      { value: 2, label: "2 lines" },
      { value: 3, label: "3 lines" },
    ],
  },
];

export const ACTIVITY_GROUPS: readonly SelectGroup<TypingActivity>[] = [
  { options: ACTIVITY_CHOICES.map(({ id, label }) => ({ value: id, label })) },
];

export const RESTART_KEY_GROUPS: readonly SelectGroup<RestartKey>[] = [
  {
    options: RESTART_KEYS.map((key) => ({
      value: key,
      label: RESTART_KEY_LABELS[key],
    })),
  },
];

const PROGRESS_LABELS: Record<ProgressStyle, string> = {
  number: "Number",
  outline: "Outline",
  bar: "Top bar",
};

export const PROGRESS_GROUPS: readonly SelectGroup<ProgressStyle>[] = [
  {
    options: PROGRESS_STYLES.map((style) => ({
      value: style,
      label: PROGRESS_LABELS[style],
    })),
  },
];

/** Offered values plus the current one, if a saved value is off the list. */
const withCurrent = (values: readonly number[], current: number) =>
  values.includes(current) ? values : [...values, current].sort((a, b) => a - b);

/** How the test ends, as one choice: "time:30" (seconds) or "words:50". */
export type LengthChoice = `time:${number}` | `words:${number}`;

export const lengthChoice = (config: TypingConfiguration): LengthChoice =>
  config.completeOn === "timeEnd"
    ? `time:${config.duration}`
    : `words:${config.wordRange}`;

export function parseLengthChoice(choice: LengthChoice): {
  unit: "time" | "words";
  amount: number;
} {
  const [unit, amount] = choice.split(":");
  return { unit: unit === "time" ? "time" : "words", amount: Number(amount) };
}

/** The durations and word counts to choose from, in two groups. */
export function lengthGroups(
  activity: ActivityDefinition,
  config: TypingConfiguration,
  custom: CustomLengths,
): SelectGroup<LengthChoice>[] {
  const durations = lengthsToChoose(
    activity.durations,
    custom.duration,
    config.duration,
  );
  const wordRanges = lengthsToChoose(
    activity.wordRanges,
    custom.wordRange,
    config.wordRange,
  );
  return [
    {
      label: "Time",
      options: durations.map((seconds) => ({
        value: `time:${seconds}` as const,
        label: `${seconds} seconds`,
      })),
    },
    {
      label: "Words",
      options: wordRanges.map((count) => ({
        value: `words:${count}` as const,
        label: `${count} words`,
      })),
    },
  ];
}

/** The fields for a length of the user's own. */
export const CUSTOM_LENGTHS = [
  { of: "duration", name: "Custom time", unit: "seconds" },
  { of: "wordRange", name: "Custom word count", unit: "words" },
] as const;

export const customLengthHint = (of: keyof CustomLengths, unit: string) =>
  `${TEST_LENGTHS[of].min} to ${TEST_LENGTHS[of].max} ${unit}, without a leaderboard`;

export const ROLLING_WINDOWS_SEC = [3, 5, 10] as const;
export const BURST_WINDOWS_SEC = [1, 2, 3, 5] as const;

/** A window length in seconds, the saved one kept on the list. */
export const secondsGroups = (
  values: readonly number[],
  current: number,
): SelectGroup<number>[] => [
  {
    options: withCurrent(values, current).map((seconds) => ({
      value: seconds,
      label: `${seconds} s`,
    })),
  },
];
