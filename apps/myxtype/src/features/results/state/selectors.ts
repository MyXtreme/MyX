import { createSelector } from "@reduxjs/toolkit";
import type { RootState } from "../../../store/store";
import {
  selectSession,
  selectStatus,
} from "../../session/state/sessionSlice";
import { selectResultsConfig } from "../../session/preferences/typingPrefsSlice";
import { sessionResults } from "../sessionResults";

/**
 * The finished run, validated and analysed. Memoised: recomputed only when
 * the session, its status or the results preferences change.
 */
export const selectSessionResults = createSelector(
  [selectSession, selectStatus, selectResultsConfig],
  sessionResults,
);

export const selectResultView = (state: RootState) => state.resultView;
