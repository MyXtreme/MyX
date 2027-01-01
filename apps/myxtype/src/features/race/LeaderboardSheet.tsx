import { Sheet } from "@myx/ui";
import {
  useLeaderboard,
  useLeaderboardSheet,
  type LeaderboardRow,
} from "./useLeaderboard";
import styles from "./leaderboard.module.css";

/** The fastest races of the chosen test. */
export function LeaderboardSheet() {
  const { open, mode, onClose } = useLeaderboardSheet();
  return (
    <Sheet
      open={open}
      onClose={onClose}
      title="Leaderboard"
      badge={<span className={styles.mode}>{mode}</span>}
    >
      <Leaderboard />
    </Sheet>
  );
}

function Leaderboard() {
  const { periods, message, rows, below, players } = useLeaderboard();
  return (
    <>
      <div className={styles.periods} role="group" aria-label="Period">
        {periods.map((period) => (
          <button
            key={period.id}
            type="button"
            className={styles.period}
            aria-pressed={period.current}
            onClick={period.onSelect}
          >
            {period.label}
          </button>
        ))}
      </div>
      <p className={styles.message} role="status">
        {message}
      </p>
      {rows.length > 0 && (
        <table className={styles.board}>
          <thead>
            <tr>
              <th scope="col">#</th>
              <th scope="col">Username</th>
              <th scope="col">WPM</th>
              <th scope="col">Accuracy</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <Row key={row.rank} {...row} />
            ))}
          </tbody>
          {below && (
            <tbody className={styles.below}>
              <Row {...below} />
            </tbody>
          )}
        </table>
      )}
      <p className={styles.note}>
        {players > 0 && `${players} ${players === 1 ? "racer" : "racers"}. `}
        Your best race counts. Everyone signed in sees your username with it.
        Days and weeks start over at midnight UTC.
      </p>
    </>
  );
}

function Row({ rank, username, wpm, accuracy, you }: LeaderboardRow) {
  return (
    <tr className={styles.row} aria-current={you || undefined}>
      <td>{rank}</td>
      <td className={styles.username} title={username}>
        {username}
        {you && <span className={styles.you}> you</span>}
      </td>
      <td>{wpm}</td>
      <td>{accuracy}</td>
    </tr>
  );
}
