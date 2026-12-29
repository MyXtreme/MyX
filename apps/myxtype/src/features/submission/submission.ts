import type { ApiError } from "@myx/shell";
import type { TypingRun } from "../../store/api";

/**
 * How far a finished run got on its way into the history:
 * - local: not sent (signed out, or not worth storing)
 * - submitting: on its way
 * - queued: the server couldn't take it now; it is sent again later
 * - outdated: this page is too old for the server; sent after a reload
 * - accepted, flagged: stored, with the server's verdict
 * - rejected: the server refused it for good
 */
export type SubmissionStatus =
  | "local"
  | "submitting"
  | "queued"
  | "outdated"
  | "rejected"
  | TypingRun["verdict"];

export interface Submission {
  status: SubmissionStatus;
  /** What the server stored, once it has. */
  run: TypingRun | null;
}

/** Sending the same run again would fail the same way. */
const REFUSALS: ReadonlySet<ApiError["code"]> = new Set([
  "invalid-request",
  "body-too-large",
  "invalid-session",
  "inconsistent-session",
  "session-conflict",
]);

interface FailedRequest {
  /** The HTTP status, or a word when there was no answer to read. */
  status?: unknown;
  data?: unknown;
}

const codeOf = (error: unknown) =>
  ((error as FailedRequest).data as Partial<ApiError> | undefined)?.code;

export const isRefused = (error: unknown) => {
  const code = codeOf(error);
  return code !== undefined && REFUSALS.has(code);
};

/**
 * Whether the next run would fail like this one did: nothing answered, the
 * user is signed out, or the server asked to slow down.
 */
export const isServerAway = (error: unknown) => {
  const { status } = error as FailedRequest;
  return typeof status !== "number" || status === 401 || status === 429;
};

/** Reads the state of a run's upload (one RTK Query mutation). */
export function submissionOf(upload: {
  data?: TypingRun;
  error?: unknown;
  isLoading: boolean;
}): Submission {
  const status = (): SubmissionStatus => {
    if (upload.isLoading) return "submitting";
    if (upload.data) return upload.data.verdict;
    if (upload.error === undefined) return "local";
    if (isRefused(upload.error)) return "rejected";
    return codeOf(upload.error) === "update-client" ? "outdated" : "queued";
  };
  return { status: status(), run: upload.data ?? null };
}
