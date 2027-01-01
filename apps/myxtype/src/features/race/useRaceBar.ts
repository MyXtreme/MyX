import { accountOpened, useGetMeQuery } from "@myx/shell";
import { useAppDispatch, useAppSelector } from "../../store/hooks";
import { selectSessionText, selectTicket } from "../session/state/sessionSlice";
import { regenerateText } from "../session/state/textThunks";
import { leaderboardOpened } from "./leaderboardSlice";

/** Whether the next race counts, and what to do about it when it doesn't. */
export function useRaceBar() {
  const dispatch = useAppDispatch();
  const { data: user } = useGetMeQuery();
  const ranked = useAppSelector(selectTicket) !== null;
  const loading = useAppSelector(selectSessionText) === null;

  const state = () => {
    if (loading) return { text: "Getting a passage", fix: null };
    if (ranked) return { text: "Ranked", fix: null };
    if (!user) {
      return {
        text: "Not ranked.",
        fix: { label: "Sign in to race", onClick: () => dispatch(accountOpened()) },
      };
    }
    return {
      text: "Not ranked: can't reach the server.",
      fix: { label: "Try again", onClick: () => dispatch(regenerateText()) },
    };
  };

  return { ...state(), onLeaderboard: () => dispatch(leaderboardOpened()) };
}
