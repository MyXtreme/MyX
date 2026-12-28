import { useMemo, useState } from "react";
import { useMediaQuery } from "@myx/hooks";
import type { TypingAnalysis } from "@myx/typing-core";
import type { Submission } from "../../submission/submission";
import { buildPassageWords, visibleCharStates } from "../passageModel";

/** Must match the sidebar breakpoint in result-card.module.css. */
const SIDEBAR_DOCKED = "(max-width: 899px)";

/**
 * The card's layout and shared passage model: whether the sidebar docks,
 * the characters and words every view uses, and the metrics sheet. The
 * server's numbers replace the local ones as soon as there are any.
 */
export function useResultCard(
  results: TypingAnalysis,
  { run }: Submission,
) {
  const docked = useMediaQuery(SIDEBAR_DOCKED);
  const [metricsOpen, setMetricsOpen] = useState(false);

  const { characterStates, showUntypedCharacters, breakdown } = results.mistakes;
  const states = useMemo(
    () => visibleCharStates(characterStates, showUntypedCharacters),
    [characterStates, showUntypedCharacters],
  );
  const words = useMemo(
    () => buildPassageWords(states, breakdown),
    [states, breakdown],
  );

  return {
    summary: run?.metrics.summary ?? results.summary,
    /** Only the server computes them. */
    details: run?.metrics.details ?? null,
    docked,
    states,
    words,
    metricsOpen,
    openMetrics: () => setMetricsOpen(true),
    closeMetrics: () => setMetricsOpen(false),
  };
}
