import { Sheet } from "@myx/ui";
import { AccountForm } from "./AccountForm";
import { AccountPanel } from "./AccountPanel";
import { useAccountOverlay } from "./useAccountOverlay";
import styles from "./account.module.css";

/**
 * The account overlay every MyX app shares. Its content is mounted only while
 * open, so a half-typed password does not outlive it.
 */
export function AccountDialog() {
  const { open, view, token, notice, user, title, onClose } =
    useAccountOverlay();
  return (
    <Sheet open={open} onClose={onClose} title={title}>
      {open && notice && (
        <p className={styles.notice} role="status">
          {notice}
        </p>
      )}
      {open &&
        (user ? (
          <AccountPanel user={user} />
        ) : (
          <AccountForm key={view} view={view} token={token} />
        ))}
    </Sheet>
  );
}
