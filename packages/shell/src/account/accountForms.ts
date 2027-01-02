import type { AccountView } from "../state/accountSlice";

export interface AccountField {
  name: "email" | "username" | "name" | "password";
  label: string;
  type: "email" | "text" | "password";
  /** Tells password managers what to fill in or save. */
  autoComplete: string;
  /** Phones start a text with a capital unless told not to. */
  autoCapitalize?: "none";
  optional?: boolean;
  minLength?: number;
  maxLength?: number;
  pattern?: string;
  /** What the pattern asks for; the browser shows it when it isn't met. */
  title?: string;
}

export interface AccountFormSpec {
  title: string;
  hint?: string;
  fields: readonly AccountField[];
  submit: string;
  /** It destroys something: the button says so with its colour. */
  danger?: boolean;
  /** Other views this one links to. */
  links: readonly { view: AccountView; label: string }[];
  /** Where a success leads. Without it the overlay closes. */
  done?: { view: AccountView; notice?: string };
}

const EMAIL: AccountField = {
  name: "email",
  label: "Email",
  type: "email",
  autoComplete: "username",
  maxLength: 254,
};

const USERNAME: AccountField = {
  name: "username",
  label: "Username (others see it)",
  type: "text",
  // Not "username": to a password manager that is the email, as you sign in
  // with it.
  autoComplete: "nickname",
  autoCapitalize: "none",
  maxLength: 20,
  pattern: "[A-Za-z0-9_]{3,20}",
  title: "3 to 20 letters, digits or underscores",
};

const NAME: AccountField = {
  name: "name",
  label: "Name (optional, only you see it)",
  type: "text",
  autoComplete: "name",
  optional: true,
  maxLength: 40,
};

const PASSWORD: AccountField = {
  name: "password",
  label: "Password",
  type: "password",
  autoComplete: "current-password",
};

const NEW_PASSWORD: AccountField = {
  ...PASSWORD,
  label: "Password (10+ characters)",
  autoComplete: "new-password",
  minLength: 10,
  maxLength: 128,
};

const TO_SIGN_IN = { view: "sign-in", label: "Sign in" } as const;

/** Every account view is the same form with other fields. */
export const ACCOUNT_FORMS: Record<AccountView, AccountFormSpec> = {
  "sign-in": {
    title: "Sign in",
    fields: [EMAIL, PASSWORD],
    submit: "Sign in",
    links: [
      { view: "sign-up", label: "Create an account" },
      { view: "forgot-password", label: "Forgot password?" },
    ],
  },
  "sign-up": {
    title: "Create an account",
    fields: [USERNAME, EMAIL, NEW_PASSWORD],
    submit: "Create account",
    links: [TO_SIGN_IN],
    // Signed in by then, so the overlay shows the account instead.
    done: { view: "sign-in" },
  },
  profile: {
    title: "Edit profile",
    fields: [USERNAME, NAME],
    submit: "Save",
    links: [{ view: "sign-in", label: "Cancel" }],
    done: { view: "sign-in" },
  },
  "delete-account": {
    title: "Delete account",
    hint: "This deletes your account with all your runs, bests and settings. Nobody can bring them back. Enter your password if you are sure.",
    fields: [PASSWORD],
    submit: "Delete for good",
    danger: true,
    links: [{ view: "sign-in", label: "Cancel" }],
    done: { view: "sign-in", notice: "Your account is deleted." },
  },
  "forgot-password": {
    title: "Forgot password",
    hint: "We'll email you a link to choose a new one.",
    fields: [EMAIL],
    submit: "Send link",
    links: [TO_SIGN_IN],
    done: {
      view: "forgot-password",
      notice: "If this email has an account, a link is on its way.",
    },
  },
  "reset-password": {
    title: "New password",
    hint: "This signs you out everywhere else.",
    fields: [NEW_PASSWORD],
    submit: "Change password",
    links: [TO_SIGN_IN],
    done: { view: "sign-in", notice: "Password changed. Sign in with it." },
  },
  "verify-email": {
    title: "Confirm your email",
    fields: [],
    submit: "Confirm email",
    links: [],
    done: { view: "sign-in", notice: "Email confirmed." },
  },
};
