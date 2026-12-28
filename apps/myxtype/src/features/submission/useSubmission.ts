import { useMemo } from "react";
import { useSubmitSessionMutation } from "../../store/api";
import { submissionOf, type Submission } from "./submission";

/**
 * The upload of one run. The listeners start it; the shared cache key lets
 * any screen follow it, so it doesn't end with the result card.
 */
export function useSubmission(sessionId: string | null): Submission {
  const [, { data, error, isLoading }] = useSubmitSessionMutation({
    fixedCacheKey: sessionId ?? "none",
  });
  return useMemo(
    () => submissionOf({ data, error, isLoading }),
    [data, error, isLoading],
  );
}
