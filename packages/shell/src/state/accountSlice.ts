import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

/**
 * The account overlay's forms. Who is signed in sees their account in place
 * of "sign-in".
 */
export type AccountView =
  | "sign-in"
  | "sign-up"
  | "forgot-password"
  | "profile"
  | "delete-account"
  | EmailLinkView;

/** Views opened by a link from an email; they need its token. */
export type EmailLinkView = "reset-password" | "verify-email";

/** The account overlay; UI state only, never persisted. */
export interface AccountState {
  open: boolean;
  view: AccountView;
  /** The emailed link's one-time token. */
  token: string | null;
  /** The outcome of the last step, shown above the next one. */
  notice: string | null;
}

export const DEFAULT_ACCOUNT_STATE: AccountState = {
  open: false,
  view: "sign-in",
  token: null,
  notice: null,
};

export const accountSlice = createSlice({
  name: "shell/account",
  initialState: DEFAULT_ACCOUNT_STATE,
  reducers: {
    accountOpened: () => ({ ...DEFAULT_ACCOUNT_STATE, open: true }),
    accountClosed: () => DEFAULT_ACCOUNT_STATE,
    accountViewChanged: (
      _state,
      { payload }: PayloadAction<{ view: AccountView; notice?: string }>,
    ) => ({
      open: true,
      view: payload.view,
      token: null,
      notice: payload.notice ?? null,
    }),
    emailLinkOpened: (
      _state,
      { payload }: PayloadAction<{ view: EmailLinkView; token: string }>,
    ) => ({ ...payload, open: true, notice: null }),
  },
});

export const {
  accountOpened,
  accountClosed,
  accountViewChanged,
  emailLinkOpened,
} = accountSlice.actions;
