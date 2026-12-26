import {
  useResendVerificationMutation,
  useSignOutMutation,
} from "../api/myxApi";
import { accountErrorMessage } from "./accountErrors";

/** The signed-in user's actions and how the last one went. */
export function useAccountPanel() {
  const [signOut, signingOut] = useSignOutMutation();
  const [resend, resending] = useResendVerificationMutation();
  const error = signingOut.error ?? resending.error;
  return {
    onSignOut: () => void signOut(),
    onResend: () => void resend(),
    pending: signingOut.isLoading || resending.isLoading,
    resent: resending.isSuccess,
    error: error ? accountErrorMessage(error) : null,
  };
}
