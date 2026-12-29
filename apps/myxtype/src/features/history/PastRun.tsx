import { ResultActions } from "../results/actions/ResultActions";
import { ResultCard } from "../results/card/ResultCard";
import resultStyles from "../results/typing-results.module.css";
import { usePastRun } from "./usePastRun";

/** A run from the history, in place of the test. */
export function PastRun({ id }: { id: string }) {
  const { card, message, onBack } = usePastRun(id);

  return (
    <div className={resultStyles.resultsArea}>
      {card ? (
        <ResultCard {...card} onBack={onBack} />
      ) : (
        <div className={resultStyles.resultWrapper}>
          <span className={resultStyles.label} role="status">
            {message}
          </span>
          <ResultActions onBack={onBack} />
        </div>
      )}
    </div>
  );
}
