import type { ApiError } from "../api/myxApi";

const UNREACHABLE = "Can't reach the server. Try again in a moment.";

const MESSAGES: Partial<Record<ApiError["code"], string>> = {
  "invalid-email": "That doesn't look like an email address.",
  "invalid-username": "Use a username of 3 to 20 letters, digits or underscores.",
  "invalid-name": "Use a name of up to 40 visible characters.",
  "invalid-password": "Use a password of 10 to 128 characters.",
  "invalid-token": "This link has expired or was already used.",
  "email-taken": "This email already has an account.",
  "username-taken": "This username is taken. Try another.",
  "invalid-credentials": "Wrong email or password.",
  "wrong-password": "That is not your password.",
  unauthenticated: "You are signed out. Sign in again.",
  "rate-limited": "Too many attempts. Wait a little and try again.",
};

/** The text for a failed request; the server's codes are mapped, not shown. */
export function accountErrorMessage(error: unknown): string {
  const { status, data } = (error ?? {}) as { status?: unknown; data?: unknown };
  // No HTTP answer, or one that is not ours (a proxy with no server behind).
  if (typeof status !== "number") return UNREACHABLE;
  const code = (data as Partial<ApiError> | null | undefined)?.code;
  return (code && MESSAGES[code]) ?? "Something went wrong. Try again.";
}
