import { useMemo, useState } from "react";
import type { TypingAnalysis } from "@myx/typing-core";
import type { Submission } from "../../submission/submission";
import { buildPassageWords, visibleCharStates } from "../passageModel";

/**
 * The card's shared passage model (the characters and words every view
 * uses) and the metrics sheet. The
 * server's numbers replace the local ones as soon as there are any.
 */
export function useResultCard(
  results: TypingAnalysis,
  { run }: Submission,
) {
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
    states,
    words,
    metricsOpen,
    openMetrics: () => setMetricsOpen(true),
    closeMetrics: () => setMetricsOpen(false),
  };
}
