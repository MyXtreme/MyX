import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { LeaderboardPeriod } from "../../store/api";

export interface LeaderboardState {
  open: boolean;
  period: LeaderboardPeriod;
}

const initialState: LeaderboardState = { open: false, period: "day" };

/** The leaderboard overlay; UI state only, never persisted. */
export const leaderboardSlice = createSlice({
  name: "leaderboard",
  initialState,
  reducers: {
    leaderboardOpened(state) {
      state.open = true;
    },
    leaderboardClosed(state) {
      state.open = false;
    },
    periodChosen(state, action: PayloadAction<LeaderboardPeriod>) {
      state.period = action.payload;
    },
  },
});

export const { leaderboardOpened, leaderboardClosed, periodChosen } =
  leaderboardSlice.actions;

interface WithLeaderboard {
  leaderboard: LeaderboardState;
}
export const selectLeaderboardOpen = (state: WithLeaderboard) =>
  state.leaderboard.open;
export const selectLeaderboardPeriod = (state: WithLeaderboard) =>
  state.leaderboard.period;
