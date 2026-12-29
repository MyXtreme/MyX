import { useMemo } from "react";
import { useModalDialog } from "@myx/hooks";
import type { RunSummary } from "@myx/typing-core";
import { detailRows, summaryRows, type RunDetails } from "./metricRows";

/** The sheet's native dialog wiring and its numbers, formatted once. */
export function useMetricsSheet(
  summary: RunSummary,
  details: RunDetails | null,
  open: boolean,
  onClose: () => void,
) {
  const dialog = useModalDialog(open, onClose);
  return {
    dialog,
    summaryRows: useMemo(() => summaryRows(summary), [summary]),
    detailRows: useMemo(() => details && detailRows(details), [details]),
  };
}
