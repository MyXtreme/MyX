/**
 * How the progress shows while typing. number: the seconds or words, above the
 * text. outline: a line around the text that drains. bar: a line along the top
 * edge of the screen that fills.
 */
export const PROGRESS_STYLES = ["number", "outline", "bar"] as const;
export type ProgressStyle = (typeof PROGRESS_STYLES)[number];

export const DEFAULT_PROGRESS_STYLE: ProgressStyle = "number";

const isStyle = (value: unknown): value is ProgressStyle =>
  (PROGRESS_STYLES as readonly unknown[]).includes(value);

/** What storage returns, the earlier { variant, direction } included. */
export function sanitizeProgressStyle(saved: unknown): ProgressStyle {
  if (isStyle(saved)) return saved;
  const old = saved as { variant?: unknown; direction?: unknown } | null;
  if (old?.variant !== "bar") return DEFAULT_PROGRESS_STYLE;
  return old.direction === "grow" ? "bar" : "outline";
}
