import { useMemo } from "react";
import { useGetRunQuery } from "../../store/api";
import { useAppDispatch, useAppSelector } from "../../store/hooks";
import { sessionResults } from "../results/sessionResults";
import { selectResultsConfig } from "../session/preferences/typingPrefsSlice";
import type { Submission } from "../submission/submission";
import { finishedLabel, modeLabel } from "./historyModel";
import { runClosed } from "./historySlice";

/**
 * A stored run's result card. The server sends the raw session, so the card
 * is computed here exactly like the one shown right after typing.
 */
export function usePastRun(id: string) {
  const dispatch = useAppDispatch();
  const config = useAppSelector(selectResultsConfig);
  const { currentData: past, isError } = useGetRunQuery(id);

  const card = useMemo(() => {
    if (!past) return null;
    const { results } = sessionResults(past.session, "finished", config);
    if (!results) return null;
    const { run } = past;
    const submission: Submission = { status: run.verdict, run };
    const caption = `${finishedLabel(run.finishedAt)} \u00b7 ${modeLabel(run.mode)}`;
    return { results, submission, caption };
  }, [past, config]);

  return {
    card,
    message:
      isError || (past && !card) ? "Can't load this run right now" : "Loading",
    onBack: () => dispatch(runClosed()),
  };
}
