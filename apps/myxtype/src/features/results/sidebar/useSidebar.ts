import { useCallback, useMemo } from "react";
import type { MistakeType, RhythmType, TypingAnalysis } from "@myx/typing-core";
import type { PassageWord } from "../passageModel";
import {
  useResultActions,
  useResultSnapshot,
  useResultSync,
} from "../state/hooks";
import { passageOverflows } from "./minimapModel";
import {
  mistakeScrollTarget,
  mistakeSegments,
  rhythmSegments,
} from "./sidebarSegments";

/**
 * The breakdown follows the canvas: rhythm beside the graph, mistake types
 * beside the passage. Selecting a segment marks it on the canvas.
 */
export function useSidebar(
  results: TypingAnalysis,
  words: readonly PassageWord[],
) {
  const view = useResultSync((state) => state.view);
  const viewport = useResultSync((state) => state.viewport);
  const { setHighlight, scrollToChar } = useResultActions();
  const snapshot = useResultSnapshot();
  const inspect = view === "inspect";

  const mistakes = useMemo(() => mistakeSegments(results), [results]);
  const rhythm = useMemo(() => rhythmSegments(results), [results]);

  const onSelect = useCallback(
    (key: string | null) => {
      if (key === null) return setHighlight(null);
      if (!inspect) {
        return setHighlight({ kind: "rhythm", type: key as RhythmType });
      }
      const type = key as MistakeType;
      setHighlight({ kind: "mistake", type });
      const target = mistakeScrollTarget(results, type, snapshot().viewport);
      if (target !== null) scrollToChar(target);
    },
    [inspect, results, setHighlight, scrollToChar, snapshot],
  );

  return {
    bar: {
      mode: view,
      title: inspect ? "Mistake types" : "Rhythm",
      hint: inspect
        ? "Pick one to find it in the text"
        : "How steady you were. Pick one to see where",
      segments: inspect ? mistakes : rhythm,
      emptyLabel: inspect ? "No mistakes. Clean run." : "Too short to tell.",
      onSelect,
    },
    showMap: inspect && passageOverflows(words, viewport),
  };
}
