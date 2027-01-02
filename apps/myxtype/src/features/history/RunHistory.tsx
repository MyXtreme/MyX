import { Trophy } from "lucide-react";
import { SettingsSection } from "@myx/shell";
import { useRunHistory } from "./useRunHistory";
import styles from "./run-history.module.css";

/**
 * MyXtype's section of the account overlay: the user's runs, newest first.
 * Choosing one opens its result card.
 */
export function RunHistory() {
  const { days, empty, failed, busy, more, onOpen } = useRunHistory();

  return (
    <SettingsSection title="History">
      {empty && (
        <p className={styles.hint}>Runs you finish while signed in show here.</p>
      )}
      {days.map((day) => (
        <div key={day.label} role="group" aria-label={day.label}>
          <h4 className={styles.day}>{day.label}</h4>
          <ul className={styles.runs}>
            {day.rows.map((row) => (
              <li key={row.id}>
                <button
                  type="button"
                  className={styles.run}
                  onClick={() => onOpen(row.id)}
                >
                  <span className={styles.wpm}>
                    {row.wpm} <span className={styles.unit}>wpm</span>
                  </span>
                  <span className={styles.accuracy}>{row.accuracy}</span>
                  <span className={styles.mode} title={row.mode}>
                    {row.mode}
                  </span>
                  <span className={styles.mark}>
                    {row.personalBest && (
                      <Trophy size={14} role="img" aria-label="personal best" />
                    )}
                    {row.flagged && "not ranked"}
                  </span>
                  <span className={styles.time}>{row.time}</span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      ))}
      {failed && (
        <p className={styles.hint} role="alert">
          Can't load your history right now.
        </p>
      )}
      {more && (
        <button
          type="button"
          className={styles.more}
          disabled={busy}
          onClick={more.onClick}
        >
          {more.label}
        </button>
      )}
    </SettingsSection>
  );
}
