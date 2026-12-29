import type { Submission } from "../../submission/submission";
import { tagText } from "./tagText";
import styles from "./run-tag.module.css";

/** Whether the server has the run and what it made of it. */
export function RunTag({ submission }: { submission: Submission }) {
  const tag = tagText(submission);
  return (
    // Always there: a live region has to exist before its text changes.
    <span
      className={styles.tag}
      role="status"
      data-tone={tag?.tone}
      title={tag?.hint}
    >
      {tag?.label}
    </span>
  );
}
