import type { MistakeType, TypingAnalysis } from "@myx/typing-core";
import { formatShare, formatTenths } from "@myx/utils";
import { mistakeIndexes } from "../passageModel";
import { MISTAKE_META } from "../presentation/mistakeMeta";
import { RHYTHM_META, RHYTHM_TYPES_IN_ORDER } from "../presentation/rhythmMeta";
import type { PassageViewport } from "../state/resultViewSlice";
import type { BarSegment } from "./stackedBarLayout";

const plural = (count: number, word: string) =>
  `${count} ${word}${count === 1 ? "" : "s"}`;

/** The mistake types as bar segments; a spam streak counts once. */
export function mistakeSegments(results: TypingAnalysis): BarSegment[] {
  return results.mistakes.breakdown.tallies.map((tally) => {
    const meta = MISTAKE_META[tally.type];
    return {
      key: tally.type,
      share: tally.share,
      colorVar: meta.colorVar,
      label: meta.label,
      value: String(tally.units),
      detail:
        tally.type === "spam"
          ? `${plural(tally.units, "streak")}, ${plural(tally.events, "key")}`
          : `${formatShare(tally.share)} of your mistakes`,
    };
  });
}

/** The rhythm types as bar segments, by share of the test's time. */
export function rhythmSegments(results: TypingAnalysis): BarSegment[] {
  const { shareByType, totalMs } = results.rhythm;
  return RHYTHM_TYPES_IN_ORDER.filter((type) => shareByType[type] > 0).map(
    (type) => {
      const meta = RHYTHM_META[type];
      return {
        key: type,
        share: shareByType[type],
        colorVar: meta.colorVar,
        label: meta.label,
        value: formatShare(shareByType[type]),
        detail: `${formatTenths(shareByType[type] * totalMs)} ${meta.description}`,
      };
    },
  );
}

/** The first mistake of this type, or null when one is already on screen. */
export function mistakeScrollTarget(
  results: TypingAnalysis,
  type: MistakeType,
  viewport: PassageViewport | null,
): number | null {
  const indexes = mistakeIndexes(results.mistakes.breakdown, type);
  const onScreen = indexes.some(
    (index) =>
      viewport !== null &&
      index >= viewport.firstChar &&
      index <= viewport.lastChar,
  );
  return onScreen ? null : (indexes[0] ?? null);
}
