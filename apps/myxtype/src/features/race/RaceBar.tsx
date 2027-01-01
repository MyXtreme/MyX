import type { MouseEvent } from "react";
import { Trophy } from "lucide-react";
import { useRaceBar } from "./useRaceBar";
import styles from "./race-bar.module.css";

// Focus stays off the buttons, or typing a space would press one.
const keepFocus = (event: MouseEvent) => event.preventDefault();

/** Under a race that hasn't started: whether it counts, and the board. */
export function RaceBar() {
  const { text, fix, onLeaderboard } = useRaceBar();
  return (
    <div className={styles.bar}>
      <span role="status">{text}</span>
      {fix && (
        <button
          type="button"
          className={styles.action}
          onMouseDown={keepFocus}
          onClick={fix.onClick}
        >
          {fix.label}
        </button>
      )}
      <button
        type="button"
        className={styles.action}
        aria-haspopup="dialog"
        aria-label="Leaderboard"
        onMouseDown={keepFocus}
        onClick={onLeaderboard}
      >
        <Trophy size={16} aria-hidden="true" />
        <span className={styles.label}>Leaderboard</span>
      </button>
    </div>
  );
}
