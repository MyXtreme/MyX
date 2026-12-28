import { Sheet } from "@myx/ui";
import { AccountForm } from "./AccountForm";
import { AccountPanel } from "./AccountPanel";
import { useAccountOverlay } from "./useAccountOverlay";
import styles from "./account.module.css";

/**
 * The account overlay every MyX app shares. A sheet drops its content once
 * closed, so a half-typed password does not outlive it.
 */
export function AccountDialog() {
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
        <AccountPanel user={user} />
      ) : (
        <AccountForm key={view} view={view} token={token} />
      )}
    </Sheet>
  );
}
