import type { ReactNode } from "react";
import type { User } from "../api/myxApi";
import { useAccountPanel } from "./useAccountPanel";
import styles from "./account.module.css";

export interface AccountPanelProps {
  user: User;
  /** The app's own sections, between the user and the actions. */
  children?: ReactNode;
}

/** Who is signed in, whether their email is confirmed, and the way out. */
export function AccountPanel({ user, children }: AccountPanelProps) {
  const { onSignOut, onResend, pending, resent, error } = useAccountPanel();
  return (
    <div className={styles.stack}>
      <div>
        <p className={styles.name}>{user.name}</p>
        <p className={styles.hint}>{user.email}</p>
      </div>
      {!user.emailVerified && (
        <p className={styles.hint} role="status">
          {resent
            ? "A new link is on its way."
            : "Confirm your email with the link we sent you."}
        </p>
      )}
      {children}
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <button
          type="button"
          className={styles.submit}
          disabled={pending}
          onClick={onSignOut}
        >
          Sign out
        </button>
        {!user.emailVerified && !resent && (
          <button
            type="button"
            className={styles.link}
            disabled={pending}
            onClick={onResend}
          >
            Send a new link
          </button>
        )}
      </div>
    </div>
  );
}
