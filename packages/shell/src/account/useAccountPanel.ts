import { useDispatch } from "react-redux";
import {
  useResendVerificationMutation,
  useSignOutMutation,
} from "../api/myxApi";
import { accountViewChanged } from "../state/accountSlice";
import { accountErrorMessage } from "./accountErrors";

/** The signed-in user's actions and how the last one went. */
export function useAccountPanel() {
  const dispatch = useDispatch();
  const [signOut, signingOut] = useSignOutMutation();
  const [resend, resending] = useResendVerificationMutation();
  const error = signingOut.error ?? resending.error;
  return {
    onEdit: () => dispatch(accountViewChanged({ view: "profile" })),
    onDelete: () => dispatch(accountViewChanged({ view: "delete-account" })),
    onSignOut: () => void signOut(),
    onResend: () => void resend(),
    pending: signingOut.isLoading || resending.isLoading,
    resent: resending.isSuccess,
    error: error ? accountErrorMessage(error) : null,
  };
}
