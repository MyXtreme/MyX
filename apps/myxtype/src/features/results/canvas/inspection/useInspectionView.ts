import { useMemo, useRef, type FocusEvent, type PointerEvent } from "react";
import type { CharState, TypingAnalysis } from "@myx/typing-core";
import { formatTime } from "@myx/utils";
import {
  buildReplayWords,
  firstMarkedIndex,
  indexPassageChars,
  mistakeIndexes,
  type PassageWord,
} from "../../passageModel";
import { useResultSync } from "../../state/hooks";
import { useMarkNavigation } from "./useMarkNavigation";
import { useMarkTooltip } from "./useMarkTooltip";
import { usePassageLayout } from "./usePassageLayout";
import { useReplayPlayer } from "./useReplayPlayer";

interface InspectionOptions {
  results: TypingAnalysis;
  states: readonly CharState[];
  words: readonly PassageWord[];
  pulseClass: string;
}

/**
 * The annotated passage: which words show (final or as replayed), the
 * replay caret, the mistake tooltip and keyboard movement between mistakes.
 */
export function useInspectionView({
  results,
  states,
  words,
  pulseClass,
}: InspectionOptions) {
  const { breakdown, events: mistakes } = results.mistakes;
  const frames = results.replay.frames;
  const player = useReplayPlayer(frames);
  const wrapRef = useRef<HTMLDivElement>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  const frame = player.engaged ? frames[player.frameIndex] : undefined;
  const replayWords = useMemo(
    () => (player.engaged ? buildReplayWords(states, mistakes, frame) : null),
    [player.engaged, states, mistakes, frame],
  );
  const shownWords = replayWords ?? words;
  const caretIndex = player.engaged ? (frame?.caretTextIndex ?? 0) : null;

  const highlight = useResultSync((state) => state.highlight);
  const highlighted = useMemo(
    () =>
      highlight?.kind === "mistake"
        ? new Set(mistakeIndexes(breakdown, highlight.type))
        : null,
    [breakdown, highlight],
  );

  const charsByIndex = useMemo(() => indexPassageChars(shownWords), [shownWords]);
  const firstMark = useMemo(() => firstMarkedIndex(shownWords), [shownWords]);

  const tooltip = useMarkTooltip(wrapRef);
  const navigation = useMarkNavigation(scrollRef);
  const { onScroll } = usePassageLayout(scrollRef, { pulseClass, caretIndex });

  const { active } = tooltip;
  const activeChar = active ? charsByIndex.get(active.index) : undefined;
  const activeMistakes = active
    ? (breakdown.mistakesByIndex.get(active.index) ?? [])
    : [];
  const tip =
    active && activeChar && activeMistakes.length > 0
      ? {
          left: active.left,
          top: active.top,
          below: active.below,
          heading: formatTime(activeMistakes[0].elapsedMs / 1000),
          mistakes: activeMistakes,
          final: {
            expected: activeChar.expected,
            typed: activeChar.typed,
            fixed: activeChar.mark.kind === "corrected",
          },
        }
      : null;

  return {
    player,
    wrapRef,
    scrollRef,
    words: shownWords,
    highlighted,
    caretIndex,
    focusIndex: navigation.focusIndex ?? firstMark,
    tip,
    passageProps: {
      onScroll: () => {
        onScroll();
        tooltip.hide();
      },
      onPointerOver: (event: PointerEvent<HTMLDivElement>) =>
        tooltip.showFor(event.target as HTMLElement),
      onPointerLeave: tooltip.hide,
      onFocus: (event: FocusEvent<HTMLDivElement>) =>
        tooltip.showFor(event.target as HTMLElement),
      onBlur: tooltip.hide,
      onKeyDown: navigation.onKeyDown,
    },
  };
}
