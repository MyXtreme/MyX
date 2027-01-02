import resultStyles from "./typing-results.module.css";
import { useSessionResults } from "./useSessionResults";
import { ResultCard } from "./card/ResultCard";
import { ResultActions } from "./actions/ResultActions";

interface TypingResultsProps {
  /** Left out after a race: its passage counts once. */
  onRetry?: () => void;
  /** Left out in a live race: the room has its own way on. */
  onNext?: () => void;
  onLeaderboard?: () => void;
}

export default function TypingResults(actions: TypingResultsProps) {
  const { results, submission, error } = useSessionResults();

  return (
    <div className={resultStyles.resultsArea}>
      {results ? (
        <ResultCard
          results={results}
          submission={submission}
          {...actions}
        />
      ) : (
        <div className={resultStyles.resultWrapper}>
          <span className={resultStyles.label}>{error}</span>
          <ResultActions {...actions} />
        </div>
      )}
    </div>
  );
}
