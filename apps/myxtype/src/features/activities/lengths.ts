import { MEASURE } from "./activities";

/**
 * The lengths to choose from, shortest first: what the activity offers, the
 * user's own, and the one in effect.
 */
export const lengthsToChoose = (
  offered: readonly number[],
  ...more: readonly (number | null)[]
): number[] =>
  [...new Set([...offered, ...more.filter((length) => length !== null)])].sort(
    (a, b) => a - b,
  );

/**
 * Whether runs of this length meet on a leaderboard: the offered ones do. The
 * same rule as the server's Mode.Ranked.
 */
export const hasLeaderboard = ({
  completeOn,
  amount,
}: {
  completeOn: string;
  amount: number;
}) =>
  (completeOn === "timeEnd" ? MEASURE.durations : MEASURE.wordRanges).includes(
    amount,
  );
