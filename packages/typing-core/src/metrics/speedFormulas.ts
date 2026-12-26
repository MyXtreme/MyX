import { clamp } from "@myx/utils";
import { CHARS_PER_WORD } from "../defaults";
import { uncorrectedChars } from "../model/counters";
import type { SpeedSample } from "./samples";

/**
 * Which characters a speed counts:
 * - raw: every character typed, mistakes and deleted ones included
 * - standard: the correct characters in the text (net speed)
 * - strict: the characters in the text, minus every mistake ever made
 *   (as a share of everything typed), corrected ones too
 */
export type AccuracyMode = "raw" | "standard" | "strict";

export const typedBetween = (from: SpeedSample, to: SpeedSample) =>
  to.typedChars - from.typedChars;
const textBetween = (from: SpeedSample, to: SpeedSample) =>
  to.textChars - from.textChars;

/** Standard words (five characters) per minute; 0 when no time passed. */
export function wordsPerMinute(characters: number, ms: number): number {
  const minutes = ms / 60000;
  if (minutes <= 0) return 0;
  return Math.max(0, characters / CHARS_PER_WORD) / minutes;
}

/**
 * 0..1 share of the counted characters that stand. Standard: the correct
 * share of the text. Strict: everything typed minus every mistake made.
 */
export function accuracyBetween(
  mode: AccuracyMode,
  from: SpeedSample,
  to: SpeedSample,
): number {
  if (mode === "raw") return 1;
  const [penalty, base] =
    mode === "strict"
      ? [to.errorChars - from.errorChars, typedBetween(from, to)]
      : [uncorrectedChars(to) - uncorrectedChars(from), textBetween(from, to)];
  if (base <= 0) return 1;
  return clamp(1 - Math.max(penalty, 0) / base, 0, 1);
}

/** WPM between two samples. Raw counts what was typed, the others the text. */
export function wpmBetween(
  mode: AccuracyMode,
  from: SpeedSample,
  to: SpeedSample,
): number {
  const characters =
    mode === "raw" ? typedBetween(from, to) : textBetween(from, to);
  return (
    wordsPerMinute(characters, to.elapsedMs - from.elapsedMs) *
    accuracyBetween(mode, from, to)
  );
}
