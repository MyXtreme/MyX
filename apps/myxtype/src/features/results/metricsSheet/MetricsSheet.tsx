import type { RunSummary } from "@myx/typing-core";
import { useMetricsSheet } from "./useMetricsSheet";
import styles from "./metrics-sheet.module.css";

interface MetricsSheetProps {
  summary: RunSummary;
  open: boolean;
  onClose: () => void;
}

/**
 * The run's summary as a short receipt. A native modal dialog: focus trap,
 * Escape and the backdrop come with it.
 */
export function MetricsSheet({ summary, open, onClose }: MetricsSheetProps) {
  const { dialog, stats } = useMetricsSheet(summary, open, onClose);

  return (
    <dialog {...dialog} className={styles.sheet} aria-labelledby="rc-metrics-title">
      <div className={styles.panel}>
        <header className={styles.head}>
          <h2 id="rc-metrics-title" className={styles.title}>
            Metrics
          </h2>
          <button
            type="button"
            className={styles.close}
            aria-label="Close"
            onClick={onClose}
          >
            close
          </button>
        </header>

        <dl className={styles.rows}>
          {stats.map((stat) => (
            <div key={stat.id} className={styles.row} title={stat.hint}>
              <dt className={styles.label}>{stat.label}</dt>
              <dd className={styles.value}>{stat.value}</dd>
            </div>
          ))}
        </dl>
      </div>
    </dialog>
  );
}
