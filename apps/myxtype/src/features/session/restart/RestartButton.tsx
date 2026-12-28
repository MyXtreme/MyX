import type { MouseEvent } from "react";
import { RotateCcw } from "lucide-react";
import styles from "./restart-button.module.css";

interface RestartButtonProps {
  /** The key that does the same. */
  keyLabel: string;
  onRestart: () => void;
}

// Focus stays off the button, or the next Space would press it.
const keepFocus = (event: MouseEvent) => event.preventDefault();

/** The way out of a running test. */
export function RestartButton({ keyLabel, onRestart }: RestartButtonProps) {
  return (
    <button
      type="button"
      className={styles.restart}
      onMouseDown={keepFocus}
      onClick={onRestart}
    >
      <RotateCcw size={16} aria-hidden="true" />
      restart
      <kbd className={styles.key}>{keyLabel}</kbd>
    </button>
  );
}
