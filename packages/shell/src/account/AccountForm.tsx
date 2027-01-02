import type { AccountView } from "../state/accountSlice";
import { focusOnOpen } from "./focusOnOpen";
import { useAccountForm } from "./useAccountForm";
import styles from "./account.module.css";

export interface AccountFormProps {
  view: AccountView;
  token: string | null;
}

/** The form for one account view, with links to the related ones. */
export function AccountForm({ view, token }: AccountFormProps) {
  const { spec, saved, pending, error, onSubmit, onView } = useAccountForm(
    view,
    token,
  );
  return (
    <form className={styles.stack} onSubmit={onSubmit}>
      {spec.hint && <p className={styles.hint}>{spec.hint}</p>}
      {spec.fields.map(({ label, optional, ...input }, index) => (
        <label key={input.name} className={styles.field}>
          <span className={styles.label}>{label}</span>
          <input
            {...input}
            ref={index === 0 ? focusOnOpen : undefined}
            className={styles.input}
            defaultValue={saved[input.name]}
            required={!optional}
          />
        </label>
      ))}
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <button
          type="submit"
          className={styles.submit}
          data-danger={spec.danger}
          disabled={pending}
        >
          {spec.submit}
        </button>
        {spec.links.map((link) => (
          <button
            key={link.view}
            type="button"
            className={styles.link}
            onClick={() => onView(link.view)}
          >
            {link.label}
          </button>
        ))}
      </div>
    </form>
  );
}
