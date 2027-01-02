import { useState, type FormEvent } from "react";
import { useDispatch } from "react-redux";
import type { ThunkDispatch, UnknownAction } from "@reduxjs/toolkit";
import { myxApi, useGetMeQuery } from "../api/myxApi";
import {
  accountClosed,
  accountViewChanged,
  type AccountView,
} from "../state/accountSlice";
import { accountErrorMessage } from "./accountErrors";
import { ACCOUNT_FORMS, type AccountField } from "./accountForms";

type Values = Record<AccountField["name"], string>;

/** The request each view sends. */
function submission(
  view: AccountView,
  { email, username, name, password }: Values,
  token: string,
) {
  const { endpoints } = myxApi;
  switch (view) {
    case "sign-in":
      return endpoints.signIn.initiate({ email, password });
    case "sign-up":
      return endpoints.signUp.initiate({ email, username, password });
    case "profile":
      return endpoints.updateMe.initiate({ username, name });
    case "delete-account":
      return endpoints.deleteMe.initiate({ password });
    case "forgot-password":
      return endpoints.requestPasswordReset.initiate({ email });
    case "reset-password":
      return endpoints.confirmPasswordReset.initiate({ token, password });
    case "verify-email":
      return endpoints.verifyEmail.initiate({ token });
  }
}

/**
 * One account form: sends it, then moves on or shows what went wrong. The
 * inputs stay uncontrolled, so a password is never held in state.
 */
export function useAccountForm(view: AccountView, token: string | null) {
  const dispatch = useDispatch<ThunkDispatch<unknown, unknown, UnknownAction>>();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { data: user } = useGetMeQuery();
  const spec = ACCOUNT_FORMS[view];
  /** What the fields start with: what the account has already. */
  const saved: Partial<Values> = user ?? {};

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (pending) return;
    const data = new FormData(event.currentTarget);
    const value = (name: AccountField["name"]) => String(data.get(name) ?? "");
    const values = {
      email: value("email").trim(),
      username: value("username"),
      name: value("name"),
      password: value("password"),
    };
    setPending(true);
    setError(null);
    try {
      // The union of thunks shares one shape; only success or failure matters.
      const request = dispatch(submission(view, values, token ?? "") as never) as {
        unwrap: () => Promise<unknown>;
      };
      await request.unwrap();
      dispatch(spec.done ? accountViewChanged(spec.done) : accountClosed());
    } catch (cause) {
      setError(accountErrorMessage(cause));
    } finally {
      setPending(false);
    }
  };

  return {
    spec,
    saved,
    pending,
    error,
    onSubmit,
    onView: (next: AccountView) => dispatch(accountViewChanged({ view: next })),
  };
}
