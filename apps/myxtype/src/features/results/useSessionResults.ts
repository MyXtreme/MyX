import { useAppSelector } from "../../store/hooks";
import { selectSession } from "../session/state/sessionSlice";
import { useSubmission } from "../submission/useSubmission";
import { selectSessionResults } from "./state/selectors";

/** The finished run's analysis, or why there is none, and its upload. */
export function useSessionResults() {
  const sessionId = useAppSelector(selectSession).header.id;
  return {
    ...useAppSelector(selectSessionResults),
    submission: useSubmission(sessionId),
  };
}
