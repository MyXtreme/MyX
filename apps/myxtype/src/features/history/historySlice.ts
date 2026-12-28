import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

export interface HistoryState {
  /** The past run whose result card is on screen instead of the test. */
  openRunId: string | null;
}

const initialState: HistoryState = { openRunId: null };

export const historySlice = createSlice({
  name: "history",
  initialState,
  reducers: {
    runOpened(state, action: PayloadAction<string>) {
      state.openRunId = action.payload;
    },
    runClosed(state) {
      state.openRunId = null;
    },
  },
});

export const { runOpened, runClosed } = historySlice.actions;

interface WithHistory {
  history: HistoryState;
}
export const selectOpenRunId = (state: WithHistory) => state.history.openRunId;
