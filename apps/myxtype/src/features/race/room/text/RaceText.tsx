import { TextView } from "../../../session/text/TextView";
import { useTextView, type TextViewModel } from "../../../session/text/useTextView";
import { useRaceEngine } from "./useRaceEngine";
import { useRivalCarets } from "./useRivalCarets";
import { useSecondsUntil } from "./useSecondsUntil";
import styles from "./race-text.module.css";

/** The text of a live race: a countdown, and then everybody's carets in it. */
export function RaceText() {
  const engine = useRaceEngine();
  const view = useTextView(engine);
  const seconds = useSecondsUntil(engine.startAt);
  return (
    <div className={styles.race}>
      <TextView
        view={view}
        notice={
          engine.status === "idle" && (
            <span className={styles.countdown} role="timer" aria-live="assertive">
              {seconds}
            </span>
          )
        }
      >
        <RivalCarets view={view} />
      </TextView>
    </div>
  );
}

function RivalCarets({ view }: { view: TextViewModel }) {
  const { rivals, setCaret } = useRivalCarets(view);
  return rivals.map(({ id, tone }) => (
    <span
      key={id}
      ref={setCaret(id)}
      className={styles.caret}
      data-tone={tone}
      aria-hidden="true"
    />
  ));
}
