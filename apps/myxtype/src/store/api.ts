import { myxApi, type ApiSchemas } from "@myx/shell";
import type { FinishedSession, TypingSession } from "@myx/typing-core";

/** A run the server stored, with the numbers it computed. */
export type TypingRun = ApiSchemas["TypingRun"];
export type TypingMode = ApiSchemas["TypingMode"];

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

/** Key logs repeat themselves: this makes an upload about ten times smaller. */
const gzip = (text: string) =>
  new Response(
    new Response(text).body!.pipeThrough(new CompressionStream("gzip")),
  ).arrayBuffer();

/** MyXtype's own endpoints, added to the API every MyX app shares. */
export const typingApi = myxApi
  .enhanceEndpoints({ addTagTypes: ["History"] })
  .injectEndpoints({
    endpoints: (build) => ({
      submitSession: build.mutation<TypingRun, FinishedSession>({
        queryFn: async (session, _api, _options, baseQuery) => {
          const { data, error } = await baseQuery({
            url: "/typing/sessions",
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              "Content-Encoding": "gzip",
            },
            body: await gzip(JSON.stringify({ session })),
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
    }),
  });

export const {
  useSubmitSessionMutation,
  useGetHistoryInfiniteQuery,
  useGetRunQuery,
} = typingApi;
