import type { TypingActivity, TypingConfiguration } from "@myx/typing-core";

export type DifficultyKey = keyof TypingConfiguration["difficulty"];

/**
 * An activity is why the user types (measure, practice, compete, explore);
 * its definition says which configurations it offers.
 */
export interface ActivityDefinition {
  id: TypingActivity;
  label: string;
  durations: readonly number[];
  wordRanges: readonly number[];
  difficulty: readonly DifficultyKey[];
}

/**
 * The API refuses runs with any other duration or word range: add a value to
 * services/core/internal/typing/ingest/integrity.go first.
 */
export const MEASURE: ActivityDefinition = {
  id: "measure",
  label: "Measure",
  durations: [15, 30, 60],
  wordRanges: [25, 50, 100],
  difficulty: ["punctuation", "numbers", "uppercase"],
};

/** Practice, compete and explore join here as they are built. */
const ACTIVITIES: Partial<Record<TypingActivity, ActivityDefinition>> = {
  measure: MEASURE,
};

export const activityDefinition = (id: TypingActivity): ActivityDefinition =>
  ACTIVITIES[id] ?? MEASURE;

/** In picker order. Unbuilt ones too: a stored run can carry any of them. */
const ACTIVITY_LABELS: Record<TypingActivity, string> = {
  measure: "Measure",
  practice: "Practice",
  compete: "Race",
  explore: "Explore",
};

export const activityLabel = (id: TypingActivity): string => ACTIVITY_LABELS[id];

/** The activities the user can switch to: only those that are built. */
export const ACTIVITY_CHOICES: readonly { id: TypingActivity; label: string }[] =
  (Object.keys(ACTIVITY_LABELS) as TypingActivity[])
    .filter((id) => ACTIVITIES[id] !== undefined)
    .map((id) => ({ id, label: ACTIVITY_LABELS[id] }));

/** With a single activity there is nothing to pick, so no picker shows. */
export const HAS_ACTIVITY_CHOICE = ACTIVITY_CHOICES.length > 1;

export const DIFFICULTY_LABELS: Record<DifficultyKey, string> = {
  punctuation: "Punctuation",
  numbers: "Numbers",
  uppercase: "Uppercase",
};
