import type { ReactNode } from "react";
import type { RunSummary } from "@myx/typing-core";
import { Sheet } from "@myx/ui";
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
 * The run's summary as a short list, the details folded under "More".
 */
export function MetricsSheet({
  summary,
  details,
  tag,
  open,
  onClose,
}: MetricsSheetProps) {
  const { summaryRows, detailRows } = useMetricsSheet(summary, details);

  return (
    <Sheet open={open} onClose={onClose} title="Metrics" badge={tag} size="sm">
      <Rows rows={summaryRows} />
      {detailRows && (
        <details>
          <summary className={styles.more}>More</summary>
          <Rows rows={detailRows} />
        </details>
      )}
    </Sheet>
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
