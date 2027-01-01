import type { TypingConfiguration } from "@myx/typing-core";
import type { TypingMode } from "../../store/api";

/** What a ticket and a leaderboard are for: one length with its modifiers. */
export type RaceMode = Omit<TypingMode, "activity">;

/** The settings that count; the same rule as the server's modeOf. */
export const raceModeOf = ({
  completeOn,
  duration,
  wordRange,
  difficulty,
}: TypingConfiguration): RaceMode => ({
  completeOn,
  amount: completeOn === "timeEnd" ? duration : wordRange,
  difficulty,
});

/** By value: synced preferences are new objects even when nothing changed. */
export const sameRaceMode = (a: RaceMode, b: RaceMode) =>
  a.completeOn === b.completeOn &&
  a.amount === b.amount &&
  a.difficulty.punctuation === b.difficulty.punctuation &&
  a.difficulty.numbers === b.difficulty.numbers &&
  a.difficulty.uppercase === b.difficulty.uppercase;
