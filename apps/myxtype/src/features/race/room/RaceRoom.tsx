import TypingResults from "../../results/TypingResults";
import { TouchTyping } from "../../session/touch/TouchTyping";
import { RaceLanes } from "./lanes/RaceLanes";
import { RoomPanel } from "./panel/RoomPanel";
import { RaceText } from "./text/RaceText";
import { useRaceRoom } from "./useRaceRoom";
import styles from "./race-room.module.css";

/**
 * A live race, in place of the test: the players' lanes on top, and under them
 * whatever is next: the way in for friends, the text, or the user's results.
 */
export function RaceRoom() {
  const view = useRaceRoom();
  return (
    <section className={styles.room} aria-label="Live race">
      {view.showLanes && <RaceLanes />}
      <p className={styles.notice} role="status">
        {view.notice}
      </p>
      {view.showText && <RaceText key={view.attempt} />}
      {view.showResults && <TypingResults />}
      {view.showPanel && <RoomPanel compact={view.showResults} />}
      {view.ended && (
        <div className={styles.ended}>
          <p>{view.ended.text}</p>
          <div className={styles.actions}>
            {view.ended.again && (
              <button
                type="button"
                className={styles.action}
                onClick={view.ended.again.onClick}
              >
                {view.ended.again.label}
              </button>
            )}
            <button
              type="button"
              className={styles.action}
              onClick={view.ended.onLeave}
            >
              Leave
            </button>
          </div>
        </div>
      )}
      {view.touch && (
        <div className={styles.touch}>
          <TouchTyping running={view.running} phone={view.touch.phone} />
        </div>
      )}
    </section>
  );
}
