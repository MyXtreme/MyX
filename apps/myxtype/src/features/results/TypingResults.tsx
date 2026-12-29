import resultStyles from "./typing-results.module.css";
import { useSessionResults } from "./useSessionResults";
import { ResultCard } from "./card/ResultCard";
import { ResultActions } from "./actions/ResultActions";

interface TypingResultsProps {
  onRetry: () => void;
  onNext: () => void;
}

export default function TypingResults({ onRetry, onNext }: TypingResultsProps) {
  const { results, submission, error } = useSessionResults();

  return (
    <div className={resultStyles.resultsArea}>
      {results ? (
        <ResultCard
          results={results}
          submission={submission}
          onRetry={onRetry}
          onNext={onNext}
        />
      ) : (
        <div className={resultStyles.resultWrapper}>
          <span className={resultStyles.label}>{error}</span>
          <ResultActions onRetry={onRetry} onNext={onNext} />
        </div>
      )}
    </div>
  );
}
