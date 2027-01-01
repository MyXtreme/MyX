import type { ReactElement } from "react";
import type { ProgressCount, ProgressUnit } from "./useTestProgress";
import styles from "./progress-number.module.css";

const NUMBER_BY_UNIT: Record<
  ProgressUnit,
  (count: ProgressCount) => ReactElement
> = {
  seconds: ({ remaining }) => (
    <div className={styles.number} role="timer" aria-label="Time remaining">
      {remaining}
    </div>
  ),
  words: ({ current: passed, total }) => (
    <div
      className={styles.number}
      aria-label="Words typed"
      aria-valuemin={0}
      aria-valuemax={total}
      aria-valuenow={passed}
    >
      {passed}
      <span className={styles.numberTotal}>/{total}</span>
    </div>
  ),
};

/** The progress as a number: the seconds left, or the words typed. */
export function ProgressNumber({ count }: { count: ProgressCount }) {
  return NUMBER_BY_UNIT[count.unit](count);
}
