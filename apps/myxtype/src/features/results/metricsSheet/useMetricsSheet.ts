import { useMemo } from "react";
import { useModalDialog } from "@myx/hooks";
import type { RunSummary } from "@myx/typing-core";
import { summaryStats } from "./summaryStats";

/** The sheet's native dialog wiring and its numbers, formatted once. */
export function useMetricsSheet(
  summary: RunSummary,
  open: boolean,
  onClose: () => void,
) {
  const dialog = useModalDialog(open, onClose);
  const stats = useMemo(() => summaryStats(summary), [summary]);
  return { dialog, stats };
}
