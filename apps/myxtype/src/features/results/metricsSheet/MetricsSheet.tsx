import type { ReactNode } from "react";
import type { RunSummary } from "@myx/typing-core";
import { CloseButton } from "@myx/ui";
import type { MetricRow, RunDetails } from "./metricRows";
import { useMetricsSheet } from "./useMetricsSheet";
import styles from "./metrics-sheet.module.css";

interface MetricsSheetProps {
  summary: RunSummary;
  /** The server's further numbers; null until it has answered. */
  details: RunDetails | null;
  /** How the run was stored, next to the title. */
  tag: ReactNode;
  open: boolean;
  onClose: () => void;
}

/**
 * The run's summary as a short receipt, the details folded under "More". A
 * native modal dialog: focus trap, Escape and the backdrop come with it.
 */
export function MetricsSheet({
  summary,
  details,
  tag,
  open,
  onClose,
}: MetricsSheetProps) {
  const { dialog, summaryRows, detailRows } = useMetricsSheet(
    summary,
    details,
    open,
    onClose,
  );

  return (
    <dialog {...dialog} className={styles.sheet} aria-labelledby="rc-metrics-title">
      <div className={styles.panel}>
        <header className={styles.head}>
          <h2 id="rc-metrics-title" className={styles.title}>
            Metrics
          </h2>
          <span className={styles.tag}>{tag}</span>
          <CloseButton onClick={onClose} />
        </header>

        <Rows rows={summaryRows} />
        {detailRows && (
          <details>
            <summary className={styles.more}>More</summary>
            <Rows rows={detailRows} />
          </details>
        )}
      </div>
    </dialog>
  );
}

function Rows({ rows }: { rows: readonly MetricRow[] }) {
  return (
    <dl className={styles.rows}>
      {rows.map((row) => (
        <div key={row.id} className={styles.row} title={row.hint}>
          <dt className={styles.label}>{row.label}</dt>
          <dd className={styles.value}>{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}
