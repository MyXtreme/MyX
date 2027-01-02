import { accountOpened, useGetMeQuery } from "@myx/shell";
import { useAppDispatch, useAppSelector } from "../../store/hooks";
import { hasLeaderboard } from "../activities/lengths";
import { selectTypingConfig } from "../session/preferences/typingPrefsSlice";
import { selectSessionText, selectTicket } from "../session/state/sessionSlice";
import { regenerateText } from "../session/state/textThunks";
import { leaderboardOpened } from "./leaderboardSlice";
import { raceModeOf } from "./raceMode";
import { enterRoom } from "./room/roomThunks";

/** Whether the next race counts, and what to do about it when it doesn't. */
export function useRaceBar() {
  const dispatch = useAppDispatch();
  const { data: user } = useGetMeQuery();
  const ranked = useAppSelector(selectTicket) !== null;
  const loading = useAppSelector(selectSessionText) === null;
  const config = useAppSelector(selectTypingConfig);

  const state = () => {
    if (loading) return { text: "Getting a passage", fix: null };
    if (!hasLeaderboard(raceModeOf(config))) {
      return { text: "This length has no leaderboard.", fix: null };
    }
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

  return {
    ...state(),
    onLeaderboard: () => dispatch(leaderboardOpened()),
    /** Against whoever is there now. */
    onQuickMatch: () => dispatch(enterRoom({ quick: true, code: null })),
    /** In a room of the user's own, by link. */
    onFriends: () => dispatch(enterRoom({ quick: false, code: null })),
  };
}
