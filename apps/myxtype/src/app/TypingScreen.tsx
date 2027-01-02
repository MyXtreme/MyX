import TypingDisplay from "../features/session/TypingDisplay";
import { RestartButton } from "../features/session/restart/RestartButton";
import { TouchTyping, TouchTypingHint } from "../features/session/touch/TouchTyping";
import { LeaderboardSheet } from "../features/race/LeaderboardSheet";
import { RaceBar } from "../features/race/RaceBar";
import { RaceRoom } from "../features/race/room/RaceRoom";
import { PastRun } from "../features/history/PastRun";
import TypingResults from "../features/results/TypingResults";
import { useTypingScreen } from "./useTypingScreen";

/** MyXtype's main: the test, then its results (or a past run's) in its place. */
export default function TypingScreen() {
  const screen = useTypingScreen();
  return (
    <main className="section" id="main">
      {screen.pastRunId !== null && <PastRun id={screen.pastRunId} />}
      {screen.showRoom && <RaceRoom />}
      {screen.showTest && <TypingDisplay attempt={screen.attempt} />}
      {screen.showResults && (
        <TypingResults
          onRetry={screen.retry}
          onNext={screen.next}
          onLeaderboard={screen.openLeaderboard}
        />
      )}
      {/* Typing only: the results screen uses this height for the card. */}
      {screen.showTest && (
        <section id="bottomer">
          {screen.showTouchTyping && (
            <TouchTyping running={screen.running} phone={screen.phone} />
          )}
          {screen.showTouchHint && <TouchTypingHint />}
          {screen.showRaceBar && <RaceBar />}
          {screen.running && (
            <RestartButton
              keyLabel={screen.restartKeyLabel}
              onRestart={screen.restart}
            />
          )}
        </section>
      )}
      <LeaderboardSheet />
    </main>
  );
}
