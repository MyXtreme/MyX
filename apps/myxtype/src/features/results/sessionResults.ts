import {
  analyzeSession,
  validateSession,
  type ResultsConfiguration,
  type TypingSession,
  type TypingStatus,
} from "@myx/typing-core";

/** A session validated and analysed, or why it can't be shown. */
export function sessionResults(
  session: TypingSession,
  status: TypingStatus,
  config: ResultsConfiguration,
) {
  const check = validateSession(session, status);
  if (!check.valid) {
    return {
      status:
        check.problem === "not-finished"
          ? ("idle" as const)
          : ("invalid" as const),
      results: null,
      error: check.error,
    };
  }
  return {
    status: "ready" as const,
    results: analyzeSession(check.session, config),
    error: null,
  };
}
