import { isAnyOf } from "@reduxjs/toolkit";
import { myxApi } from "@myx/shell";
import {
  summarizeSession,
  validateSession,
  type FinishedSession,
} from "@myx/typing-core";
import {
  typingApi,
  type SessionUpload,
  type TypingRun,
} from "../../store/api";
import type { AppStartListening } from "../../store/listeners";
import type { AppDispatch, RootState } from "../../store/store";
import { selectTicket, sessionFinished } from "../session/state/sessionSlice";
import { pendingSessions } from "./pendingSessions";
import { isRefused, isServerAway } from "./submission";

const { submitSession } = typingApi.endpoints;
const { getRunningMutationThunk } = typingApi.util;

const selectUserId = (state: RootState) =>
  myxApi.endpoints.getMe.select()(state).data?.id;

/** Both sides run the same formulas, so a difference is a bug in one. */
function reportDifferences(session: FinishedSession, run: TypingRun) {
  const local = summarizeSession(session);
  const { summary } = run.metrics;
  const names = Object.keys(local) as (keyof typeof local)[];
  const different = names.filter((name) => local[name] !== summary[name]);
  if (different.length > 0) {
    console.error("The server computed other numbers for this run", {
      id: run.id,
      different,
      local,
      server: summary,
    });
  }
}

/** Sends one run; it leaves the outbox once the server has settled it. */
async function send(dispatch: AppDispatch, upload: SessionUpload) {
  const { id } = upload.session.header;
  const { data: run, error } = await dispatch(
    submitSession.initiate(upload, { fixedCacheKey: id }),
  );
  if (run || isRefused(error)) pendingSessions.remove(id);
  if (run) reportDifferences(upload.session, run);
  return error;
}

/** Sends the user's waiting runs, oldest first, until the server is away. */
async function sendWaiting(dispatch: AppDispatch, getState: () => RootState) {
  const userId = selectUserId(getState());
  if (userId === undefined) return;
  for (const upload of pendingSessions.of(userId)) {
    const { id } = upload.session.header;
    // Someone else (the finish, another trigger, another tab) got to it.
    const running = dispatch(getRunningMutationThunk("submitSession", id));
    if (running || !pendingSessions.has(id)) continue;
    const error = await send(dispatch, upload);
    if (error && isServerAway(error)) return;
  }
}

/**
 * Finished runs go to the server from here and not from the result card, so
 * an upload outlives the screen. A run waits in the outbox until the server
 * has answered for it. The waiting ones are sent when the user becomes known
 * (page load, sign-in), when the browser is back online, and after a new run
 * got through. The server stores a run once however often it is sent.
 */
export function startSubmissionListeners(startListening: AppStartListening) {
  startListening({
    actionCreator: sessionFinished,
    effect: async ({ payload }, api) => {
      const check = validateSession(payload, "finished");
      const userId = selectUserId(api.getState());
      if (!check.valid || userId === undefined) return;
      const ticket = selectTicket(api.getState())?.id ?? undefined;
      const upload: SessionUpload = { session: check.session, ticket };
      pendingSessions.add({ userId, ...upload });
      const error = await send(api.dispatch, upload);
      if (!error) await sendWaiting(api.dispatch, api.getState);
    },
  });

  // Nobody is left to send them for, and nothing of a deleted account stays.
  startListening({
    matcher: myxApi.endpoints.deleteMe.matchFulfilled,
    effect: (_action, api) => {
      const userId = selectUserId(api.getOriginalState());
      if (userId === undefined) return;
      for (const { session } of pendingSessions.of(userId)) {
        pendingSessions.remove(session.header.id);
      }
    },
  });

  startListening({
    matcher: isAnyOf(
      myxApi.endpoints.getMe.matchFulfilled,
      myxApi.internalActions.onOnline,
    ),
    effect: (_action, api) => sendWaiting(api.dispatch, api.getState),
  });
}
