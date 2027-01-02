import type { ReactNode } from "react";
import { Sheet } from "@myx/ui";
import { PrivacyLink } from "../PrivacyLink";
import { AccountForm } from "./AccountForm";
import { AccountPanel } from "./AccountPanel";
import { useAccountOverlay } from "./useAccountOverlay";
import styles from "./account.module.css";

export interface AccountDialogProps {
  /** The app's own sections, shown to a signed-in user. */
  children?: ReactNode;
}

/**
 * The account overlay every MyX app shares. A sheet drops its content once
 * closed, so a half-typed password does not outlive it.
 */
export function AccountDialog({ children }: AccountDialogProps) {
  const { open, view, token, notice, user, title, onClose } =
    useAccountOverlay();
  return (
    <Sheet open={open} onClose={onClose} title={title}>
      {notice && (
        <p className={styles.notice} role="status">
          {notice}
        </p>
      )}
      {user ? (
        <AccountPanel user={user}>{children}</AccountPanel>
      ) : (
        <AccountForm key={view} view={view} token={token} />
      )}
      <p className={styles.privacy}>
        <PrivacyLink />
      </p>
    </Sheet>
  );
}
