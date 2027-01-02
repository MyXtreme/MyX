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
 * These lengths have a leaderboard: to change one, change Mode.Ranked in
 * services/core/internal/typing/ingest/ticket.go too. Users can add a length of
 * their own in the settings (TEST_LENGTHS in @myx/typing-core).
 */
export const MEASURE: ActivityDefinition = {
  id: "measure",
  label: "Measure",
  durations: [15, 30, 60],
  wordRanges: [25, 50, 100],
  difficulty: ["punctuation", "numbers", "uppercase"],
};

/** Ranked runs: the server picks the passage, one leaderboard per mode. */
const COMPETE: ActivityDefinition = { ...MEASURE, id: "compete", label: "Race" };

const ACTIVITIES: Record<TypingActivity, ActivityDefinition> = {
  measure: MEASURE,
  compete: COMPETE,
  // TODO: practice, explore
};

export const activityDefinition = (id: TypingActivity): ActivityDefinition =>
  ACTIVITIES[id];

/** In picker order. */
const ACTIVITY_LABELS: Record<TypingActivity, string> = {
  measure: MEASURE.label,
  compete: COMPETE.label,
  // TODO: with the activities themselves
  // practice: "Practice",
  // explore: "Explore",
};

/** Any id: the API can name activities this version does not have. */
export const activityLabel = (id: string): string =>
  ACTIVITY_LABELS[id as TypingActivity] ?? id;

/** The activities the user can switch to. */
export const ACTIVITY_CHOICES: readonly { id: TypingActivity; label: string }[] =
  (Object.keys(ACTIVITY_LABELS) as TypingActivity[]).map((id) => ({
    id,
    label: ACTIVITY_LABELS[id],
  }));

/** With a single activity there is nothing to pick: it is only named. */
export const HAS_ACTIVITY_CHOICE = ACTIVITY_CHOICES.length > 1;

export const DIFFICULTY_LABELS: Record<DifficultyKey, string> = {
  punctuation: "Punctuation",
  numbers: "Numbers",
  uppercase: "Uppercase",
};
