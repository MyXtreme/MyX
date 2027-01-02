import { useEffect } from "react";
import { useDispatch, useSelector } from "react-redux";
import { useGetMeQuery } from "../api/myxApi";
import {
  accountClosed,
  accountOpened,
  emailLinkOpened,
} from "../state/accountSlice";
import { selectAccount } from "../state/shellReducer";
import { ACCOUNT_FORMS } from "./accountForms";
import { parseEmailLink } from "./emailLink";

/** The profile button's side of the overlay. */
export function useAccountButton() {
  const dispatch = useDispatch();
  const { open } = useSelector(selectAccount);
  const { data: user } = useGetMeQuery();
  return {
    open,
    title: user ? user.username : "Sign in",
    onOpen: () => dispatch(accountOpened()),
  };
}

/** What the account overlay shows: the signed-in user, or a form. */
export function useAccountOverlay() {
  const dispatch = useDispatch();
  const { open, view, token, notice } = useSelector(selectAccount);
  const { data } = useGetMeQuery();
  // Some forms come before the account: an emailed link's, which works whoever
  // is signed in, and those that change the account itself.
  const changing = view === "profile" || view === "delete-account";
  const user = token === null && !changing ? data : null;

  // The token leaves the address bar and the history as soon as it is read.
  useEffect(() => {
    const openLink = () => {
      const link = parseEmailLink(window.location.hash);
      if (!link) return;
      const { pathname, search } = window.location;
      window.history.replaceState(null, "", pathname + search);
      dispatch(emailLinkOpened(link));
    };
    openLink();
    window.addEventListener("hashchange", openLink);
    return () => window.removeEventListener("hashchange", openLink);
  }, [dispatch]);

  return {
    open,
    view,
    token,
    notice,
    user,
    title: user ? "Account" : ACCOUNT_FORMS[view].title,
    onClose: () => dispatch(accountClosed()),
  };
}
