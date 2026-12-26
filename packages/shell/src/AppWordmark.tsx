import styles from "./app-wordmark.module.css";

export interface AppWordmarkProps {
  /** The app's part of the MyX name: "type" → MyXtype. */
  appName: string;
}

/**
 * The app's name with the MyX mark as its X. The paths are those of
 * brand/logo/mark.svg; the viewBox is cut to the letter's own width, so the
 * rising stroke reaches over the next letter.
 */
export function AppWordmark({ appName }: AppWordmarkProps) {
  return (
    <h1 className={styles.wordmark} aria-label={`MyX${appName}`}>
      My
      <svg className={styles.mark} viewBox="4 9 82 80" aria-hidden="true">
        <path className={styles.in} d="M6 29H34L84 89H56Z" />
        <path className={styles.out} d="M2 89H20L98 9H80Z" />
        <path
          className={styles.crossing}
          d="M31.12 59.14L46.21 43.65L54.51 53.61L39.41 69.09Z"
        />
      </svg>
      {appName}
    </h1>
  );
}
