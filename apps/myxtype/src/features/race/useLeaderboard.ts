import { useGetMeQuery } from "@myx/shell";
import { formatPercentOf100 } from "@myx/utils";
import {
  useGetLeaderboardQuery,
  type LeaderboardEntry,
  type LeaderboardPeriod,
} from "../../store/api";
import { useAppDispatch, useAppSelector } from "../../store/hooks";
import { hasLeaderboard } from "../activities/lengths";
import { lengthLabel } from "../history/historyModel";
import { selectTypingConfig } from "../session/preferences/typingPrefsSlice";
import {
  leaderboardClosed,
  periodChosen,
  selectLeaderboardOpen,
  selectLeaderboardPeriod,
} from "./leaderboardSlice";
import { raceModeOf } from "./raceMode";

const PERIODS: readonly { id: LeaderboardPeriod; label: string }[] = [
  { id: "day", label: "Today" },
  { id: "week", label: "This week" },
  { id: "all", label: "All time" },
];

export interface LeaderboardRow {
  rank: number;
  username: string;
  /** To the hundredth, as the board compares them. */
  wpm: string;
  accuracy: string;
  you: boolean;
}

const rowOf = (entry: LeaderboardEntry, you: boolean): LeaderboardRow => ({
  rank: entry.rank,
  username: entry.username,
  wpm: entry.wpm.toFixed(2),
  accuracy: formatPercentOf100(entry.accuracy),
  you,
});

/** The overlay around the board, and the mode it is for: the chosen test's. */
export function useLeaderboardSheet() {
  const dispatch = useAppDispatch();
  return {
    open: useAppSelector(selectLeaderboardOpen),
    mode: lengthLabel(raceModeOf(useAppSelector(selectTypingConfig))),
    onClose: () => dispatch(leaderboardClosed()),
  };
}

/** The board of the chosen test and period. */
export function useLeaderboard() {
  const dispatch = useAppDispatch();
  const mode = raceModeOf(useAppSelector(selectTypingConfig));
  const period = useAppSelector(selectLeaderboardPeriod);
  const { data: user } = useGetMeQuery();
  const exists = hasLeaderboard(mode);
  const { currentData: board, isError } = useGetLeaderboardQuery(
    { ...mode, period },
    // Others race too: a board is never kept from one opening to the next.
    { skip: !user || !exists, refetchOnMountOrArgChange: true },
  );

  const message = (): string | null => {
    if (!exists) return "This length has no leaderboard.";
    if (!user) return "Sign in to see the leaderboard.";
    if (isError) return "Can't load the leaderboard right now.";
    if (!board) return "Loading";
    return board.entries.length === 0 ? "Nobody has raced here yet." : null;
  };

  const you = board?.you ?? null;
  const listed = board?.entries.some(({ rank }) => rank === you?.rank);

  return {
    periods: PERIODS.map(({ id, label }) => ({
      id,
      label,
      current: id === period,
      onSelect: () => dispatch(periodChosen(id)),
    })),
    message: message(),
    rows: (board?.entries ?? []).map((entry) =>
      rowOf(entry, entry.rank === you?.rank),
    ),
    /** The user's own place, when it is below the listed ones. */
    below: you && !listed ? rowOf(you, true) : null,
    players: board?.players ?? 0,
  };
}
