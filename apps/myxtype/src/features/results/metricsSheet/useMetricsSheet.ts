import { useMemo } from "react";
import type { RunSummary } from "@myx/typing-core";
import { detailRows, summaryRows, type RunDetails } from "./metricRows";

/** The sheet's numbers, formatted once. */
export function useMetricsSheet(
  summary: RunSummary,
  details: RunDetails | null,
) {
  return {
    summaryRows: useMemo(() => summaryRows(summary), [summary]),
    detailRows: useMemo(() => details && detailRows(details), [details]),
  };
}
