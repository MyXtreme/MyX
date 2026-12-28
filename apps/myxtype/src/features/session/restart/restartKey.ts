import type { InputKeyEvent } from "@myx/input";

/** The keys that can drop a running test, as KeyboardEvent.key names them. */
export const RESTART_KEYS = ["Tab", "Enter", "Escape"] as const;
export type RestartKey = (typeof RESTART_KEYS)[number];

export const RESTART_KEY_LABELS: Record<RestartKey, string> = {
  Tab: "Tab",
  Enter: "Enter",
  Escape: "Esc",
};

export const isRestartPress = (press: InputKeyEvent, key: RestartKey) =>
  press.key === key && !press.ctrlKey && !press.altKey && !press.metaKey;
