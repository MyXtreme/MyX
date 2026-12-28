import clsx from "clsx";
import TypingDisplay from "../features/session/TypingDisplay";
import { PastRun } from "../features/history/PastRun";
import TypingResults from "../features/results/TypingResults";
import { useTypingScreen } from "./useTypingScreen";

/** MyXtype's main: the test, then its results (or a past run's) in its place. */
export default function TypingScreen() {
  const { pastRunId, showTest, showResults, immersive, retry, next } =
    useTypingScreen();
  return (
    <main className="section" id="main">
      {pastRunId !== null && <PastRun id={pastRunId} />}
      {showTest && <TypingDisplay />}
      {showResults && <TypingResults onRetry={retry} onNext={next} />}
      {/* Typing only: the results screen uses this height for the card. */}
      {showTest && (
        <section
          className={clsx({ "fade-out": immersive })}
          id="bottomer"
        ></section>
      )}
    </main>
  );
}
