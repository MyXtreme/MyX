import {
  createListenerMiddleware,
  type ThunkDispatch,
  type UnknownAction,
} from "@reduxjs/toolkit";
import {
  myxApi,
  type PreferenceEntry,
  type PreferenceKey,
} from "../api/myxApi";
import { preferencesHydrated } from "./preferencesHydrated";
import type { PreferenceStorage } from "./preferenceStorage";
import { selectIsImmersive, type ShellRootState } from "./shellReducer";

/** A saved part of the state: its storage key and where to find it. */
export interface PreferenceDocument {
  key: PreferenceKey;
  select: (state: ShellRootState) => unknown;
}

/** Kept next to each document: whose copy it is and when it last changed. */
interface SyncMark {
  userId: string;
  updatedAt: string;
  /** Changed here, and no upload of it was confirmed yet. */
  pending: boolean;
}

type SyncDispatch = ThunkDispatch<ShellRootState, unknown, UnknownAction>;

/** How long a document must stay unchanged before it is uploaded. */
const UPLOAD_DELAY_MS = 1000;

const markKey = (key: PreferenceKey) => `${key}.sync`;

/**
 * What to do with one document once the user is known. The account wins,
 * unless this user changed the document here later and it was not uploaded.
 * Only such a change compares clocks: a clock that runs ahead would otherwise
 * make this device win on every load.
 */
function reconcile(
  userId: string,
  mark: SyncMark | null,
  remote: PreferenceEntry | undefined,
  savedHere: boolean,
): "take" | "upload" | "keep" {
  // Defaults nobody chose are not worth an account's first copy.
  if (!remote) return savedHere ? "upload" : "keep";
  if (mark?.userId !== userId) return "take";
  const ahead = Date.parse(mark.updatedAt) - Date.parse(remote.updatedAt);
  if (ahead === 0) return "keep";
  return mark.pending && ahead > 0 ? "upload" : "take";
}

/**
 * The time of a change made now. Always later than the copy it was made on,
 * or a slow clock would make the server drop it.
 */
function changedAt(mark: SyncMark | null) {
  const previous = mark ? Date.parse(mark.updatedAt) : 0;
  return new Date(Math.max(Date.now(), previous + 1)).toISOString();
}

/**
 * Keeps the saved documents in step with the signed-in user's account:
 * - the user becomes known (page load, sign-in) → take or upload each one
 * - a document changes → upload it once it settles
 * A failed upload needs no retry of its own: its mark stays pending, so the
 * next load uploads it.
 */
export function createPreferenceSync(
  documents: readonly PreferenceDocument[],
  storage: PreferenceStorage,
) {
  const listeners = createListenerMiddleware();
  const startListening = listeners.startListening.withTypes<
    ShellRootState,
    SyncDispatch
  >();
  /** Whose account this page saves to; null until it has their copies. */
  let syncedUser: string | null = null;

  const loadMark = (key: PreferenceKey): SyncMark | null => {
    const saved = storage.load(markKey(key)) as Partial<SyncMark> | null | undefined;
    if (typeof saved?.userId !== "string") return null;
    if (typeof saved.updatedAt !== "string") return null;
    if (Number.isNaN(Date.parse(saved.updatedAt))) return null;
    const { userId, updatedAt, pending } = saved;
    return { userId, updatedAt, pending: pending === true };
  };
  const saveMark = (key: PreferenceKey, mark: SyncMark | null) =>
    storage.save(markKey(key), mark);

  const upload = async (
    dispatch: SyncDispatch,
    key: PreferenceKey,
    value: unknown,
    mark: SyncMark,
  ) => {
    const { error } = await dispatch(
      myxApi.endpoints.putPreference.initiate(
        {
          key,
          value: value as PreferenceEntry["value"],
          updatedAt: mark.updatedAt,
        },
        { track: false },
      ),
    );
    // Unless it changed again, or the user signed out, in the meantime.
    if (!error && loadMark(key)?.updatedAt === mark.updatedAt) {
      saveMark(key, { ...mark, pending: false });
    }
  };

  startListening({
    matcher: myxApi.endpoints.getMe.matchFulfilled,
    effect: async ({ payload: user }, api) => {
      api.cancelActiveListeners();
      if (user && user.id === syncedUser) return;
      syncedUser = null;
      if (!user) {
        // Signed out: the settings now belong to the device, not to a user.
        for (const { key } of documents) {
          if (loadMark(key)) saveMark(key, null);
        }
        return;
      }

      const { data: entries } = await api.pause(
        api.dispatch(
          myxApi.endpoints.getPreferences.initiate(undefined, {
            subscribe: false,
            forceRefetch: true,
          }),
        ),
      );
      if (!entries) return; // unreachable; the next load tries again
      // New settings must not change what the user is in the middle of.
      if (selectIsImmersive(api.getState())) {
        await api.condition((_action, state) => !selectIsImmersive(state));
      }

      const taken: Partial<Record<PreferenceKey, unknown>> = {};
      for (const { key, select } of documents) {
        const mark = loadMark(key);
        const remote = entries[key];
        const savedHere = storage.load(key) !== undefined;
        const step = reconcile(user.id, mark, remote, savedHere);
        if (step === "take" && remote) {
          taken[key] = remote.value;
          saveMark(key, {
            userId: user.id,
            updatedAt: remote.updatedAt,
            pending: false,
          });
        } else if (step === "upload") {
          const own =
            mark?.userId === user.id
              ? { ...mark, pending: true }
              : { userId: user.id, updatedAt: changedAt(null), pending: true };
          saveMark(key, own);
          void upload(api.dispatch, key, select(api.getState()), own);
        }
      }
      syncedUser = user.id;
      if (Object.keys(taken).length > 0) api.dispatch(preferencesHydrated(taken));
    },
  });

  // One listener per document, so each has its own delay to restart.
  for (const { key, select } of documents) {
    startListening({
      predicate: (action, current, previous) =>
        select(current) !== select(previous) &&
        !preferencesHydrated.match(action),
      effect: async (_action, api) => {
        api.cancelActiveListeners();
        const previous = loadMark(key);
        // Offline the user is not known yet, but their mark still is.
        const userId = syncedUser ?? previous?.userId;
        if (!userId) return;
        const mark = { userId, updatedAt: changedAt(previous), pending: true };
        saveMark(key, mark);
        await api.delay(UPLOAD_DELAY_MS);
        if (syncedUser !== userId) return;
        void upload(api.dispatch, key, select(api.getState()), mark);
      },
    });
  }

  return listeners.middleware;
}
