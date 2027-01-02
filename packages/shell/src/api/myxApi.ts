import { createApi, fetchBaseQuery } from "@reduxjs/toolkit/query/react";
import type { components, operations } from "./schema";

/** The signed-in user, as the server sends it. */
export type User = components["schemas"]["User"];
/** Every type of the API contract, for the endpoints an app adds. */
export type ApiSchemas = components["schemas"];
export type ApiError = ApiSchemas["Error"];
/** The documents the server keeps for an account; a new one starts there. */
export type PreferenceKey = components["schemas"]["PreferenceKey"];
export type PreferenceEntry = components["schemas"]["PreferenceEntry"];
export type PreferenceEntries = Partial<Record<PreferenceKey, PreferenceEntry>>;

type Body<Operation extends keyof operations> =
  operations[Operation] extends {
    requestBody: { content: { "application/json": infer B } };
  }
    ? B
    : never;

/**
 * The API every MyX app shares: accounts and synced preferences. An app adds
 * its own endpoints with `myxApi.injectEndpoints`. The session is an httpOnly
 * cookie, so no token ever passes through here.
 */
export const myxApi = createApi({
  reducerPath: "myxApi",
  baseQuery: fetchBaseQuery({
    // Absolute, because outside a browser (tests) fetch rejects "/v1".
    baseUrl: `${globalThis.location?.origin ?? ""}/v1`,
    credentials: "include",
    // The server refuses unsafe methods without it (CSRF protection). Set
    // here because a request's own headers would replace a `headers` option.
    prepareHeaders: (headers) => {
      headers.set("X-MyX-CSRF", "1");
    },
  }),
  tagTypes: ["User"],
  endpoints: (build) => ({
    /** The signed-in user, or null: being signed out is not an error. */
    getMe: build.query<User | null, void>({
      query: () => ({
        url: "/me",
        validateStatus: ({ ok, status }) => ok || status === 401,
      }),
      transformResponse: (body: User, meta) =>
        meta?.response?.status === 401 ? null : body,
      providesTags: ["User"],
    }),
    updateMe: build.mutation<User, Body<"updateMe">>({
      query: (body) => ({ url: "/me", method: "PATCH", body }),
      // The answer is the user as they are now: no need to ask again.
      onQueryStarted: async (_body, { dispatch, queryFulfilled }) => {
        try {
          const { data } = await queryFulfilled;
          dispatch(myxApi.util.updateQueryData("getMe", undefined, () => data));
        } catch {
          // Nothing changed; the caller shows the error.
        }
      },
    }),
    signUp: build.mutation<User, Body<"signUp">>({
      query: (body) => ({ url: "/auth/sign-up", method: "POST", body }),
      invalidatesTags: (_user, error) => (error ? [] : ["User"]),
    }),
    signIn: build.mutation<User, Body<"signIn">>({
      query: (body) => ({ url: "/auth/sign-in", method: "POST", body }),
      invalidatesTags: (_user, error) => (error ? [] : ["User"]),
    }),
    signOut: build.mutation<void, void>({
      query: () => ({ url: "/auth/sign-out", method: "POST" }),
      // Nothing cached for this user may survive for the next one.
      onQueryStarted: async (_arg, { dispatch, queryFulfilled }) => {
        try {
          await queryFulfilled;
        } catch {
          return; // still signed in; the caller shows the error
        }
        dispatch(myxApi.util.resetApiState());
      },
    }),
    deleteMe: build.mutation<void, Body<"deleteMe">>({
      query: (body) => ({ url: "/me/delete", method: "POST", body }),
      onQueryStarted: async (_body, { dispatch, queryFulfilled }) => {
        try {
          await queryFulfilled;
        } catch {
          return; // the account is still there; the caller shows the error
        }
        dispatch(myxApi.util.resetApiState());
      },
    }),
    verifyEmail: build.mutation<void, Body<"verifyEmail">>({
      query: (body) => ({ url: "/auth/verify-email", method: "POST", body }),
      invalidatesTags: (_result, error) => (error ? [] : ["User"]),
    }),
    resendVerification: build.mutation<void, void>({
      query: () => ({ url: "/auth/verify-email/resend", method: "POST" }),
    }),
    requestPasswordReset: build.mutation<void, Body<"requestPasswordReset">>({
      query: (body) => ({ url: "/auth/password-reset", method: "POST", body }),
    }),
    confirmPasswordReset: build.mutation<void, Body<"confirmPasswordReset">>({
      query: (body) => ({
        url: "/auth/password-reset/confirm",
        method: "POST",
        body,
      }),
      // The server ended every session, this browser's included.
      invalidatesTags: (_result, error) => (error ? [] : ["User"]),
    }),
    // Both belong to state/preferenceSync.ts. No tags: the slices hold the
    // preferences, so no view reads them from this cache.
    getPreferences: build.query<PreferenceEntries, void>({
      query: () => "/me/preferences",
      transformResponse: (body: { entries: PreferenceEntries }) => body.entries,
    }),
    putPreference: build.mutation<void, Body<"putPreference">>({
      query: (body) => ({ url: "/me/preferences", method: "PUT", body }),
    }),
  }),
});

export const {
  useGetMeQuery,
  useSignOutMutation,
  useResendVerificationMutation,
} = myxApi;
