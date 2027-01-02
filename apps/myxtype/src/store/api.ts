import { myxApi, type ApiSchemas } from "@myx/shell";
import type { FinishedSession, TypingSession } from "@myx/typing-core";

/** A run the server stored, with the numbers it computed. */
export type TypingRun = ApiSchemas["TypingRun"];
export type TypingMode = ApiSchemas["TypingMode"];
/** A passage for one ranked run. */
export type IssuedTicket = ApiSchemas["RunTicket"];
/** A way into a live race room. */
export type RaceTicket = ApiSchemas["RaceTicket"];
export type TypingUserSettings = ApiSchemas["TypingSettings"];
export type Leaderboard = ApiSchemas["Leaderboard"];
export type LeaderboardEntry = ApiSchemas["LeaderboardEntry"];
export type LeaderboardPeriod = ApiSchemas["LeaderboardPeriod"];

/** A finished run on its way to the server. */
export interface SessionUpload {
  session: FinishedSession;
  /** The ticket a ranked run was typed with. */
  ticket?: string;
}

/** A stored run with its raw record, enough to rebuild its result card. */
export interface PastRun {
  run: TypingRun;
  session: TypingSession;
}

interface HistoryPage {
  items: TypingRun[];
  /** The next page's cursor, null on the last page. */
  next: string | null;
}

/** Long enough for a slow connection; after it the run is sent again later. */
const UPLOAD_TIMEOUT_MS = 30_000;
/** The user is waiting for the passage; after it they get an unranked one. */
const TICKET_TIMEOUT_MS = 8_000;

/** Key logs repeat themselves: this makes an upload about ten times smaller. */
const gzip = (text: string) =>
  new Response(
    new Response(text).body!.pipeThrough(new CompressionStream("gzip")),
  ).arrayBuffer();

/** MyXtype's own endpoints, added to the API every MyX app shares. */
export const typingApi = myxApi
  .enhanceEndpoints({ addTagTypes: ["History", "TypingSettings"] })
  .injectEndpoints({
    endpoints: (build) => ({
      submitSession: build.mutation<TypingRun, SessionUpload>({
        queryFn: async (upload, _api, _options, baseQuery) => {
          const { data, error } = await baseQuery({
            url: "/typing/sessions",
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              "Content-Encoding": "gzip",
            },
            body: await gzip(JSON.stringify(upload)),
            timeout: UPLOAD_TIMEOUT_MS,
          });
          return error ? { error } : { data: data as TypingRun };
        },
        invalidatesTags: (_run, error) => (error ? [] : ["History"]),
      }),
      /** Newest first. The user's id keeps each account's pages apart. */
      getHistory: build.infiniteQuery<HistoryPage, string, string | null>({
        infiniteQueryOptions: {
          initialPageParam: null,
          getNextPageParam: (page) => page.next,
        },
        query: ({ pageParam }) => ({
          url: "/typing/sessions",
          params: pageParam === null ? undefined : { cursor: pageParam },
        }),
        providesTags: ["History"],
      }),
      getRun: build.query<PastRun, string>({
        query: (id) => `/typing/sessions/${id}`,
        providesTags: ["History"],
      }),
      createTicket: build.mutation<IssuedTicket, Omit<TypingMode, "activity">>({
        query: (body) => ({
          url: "/typing/tickets",
          method: "POST",
          body,
          timeout: TICKET_TIMEOUT_MS,
        }),
      }),
      /** For a friend's room, a new one, or a quick match. */
      createRaceTicket: build.mutation<
        RaceTicket,
        { room?: string; quick?: boolean }
      >({
        query: (body) => ({
          url: "/typing/race-tickets",
          method: "POST",
          body,
          timeout: TICKET_TIMEOUT_MS,
        }),
      }),
      getTypingSettings: build.query<TypingUserSettings, void>({
        query: () => "/typing/settings",
        providesTags: ["TypingSettings"],
      }),
      updateTypingSettings: build.mutation<void, TypingUserSettings>({
        query: (body) => ({ url: "/typing/settings", method: "PUT", body }),
        // Shown at once; asked for again only if it didn't work.
        onQueryStarted: async (body, { dispatch, queryFulfilled }) => {
          const change = dispatch(
            typingApi.util.updateQueryData("getTypingSettings", undefined, () => body),
          );
          try {
            await queryFulfilled;
          } catch {
            change.undo();
          }
        },
      }),
      getLeaderboard: build.query<
        Leaderboard,
        Omit<TypingMode, "activity"> & { period: LeaderboardPeriod }
      >({
        query: ({ difficulty, ...params }) => ({
          url: "/typing/leaderboard",
          params: { ...params, ...difficulty },
        }),
      }),
    }),
  });

export const {
  useSubmitSessionMutation,
  useGetHistoryInfiniteQuery,
  useGetRunQuery,
  useGetLeaderboardQuery,
  useGetTypingSettingsQuery,
  useUpdateTypingSettingsMutation,
} = typingApi;
