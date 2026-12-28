import {
  combineReducers,
  configureStore,
  type EnhancedStore,
  type Middleware,
  type ReducersMapObject,
  type StateFromReducersMapObject,
  type ThunkDispatch,
  type UnknownAction,
} from "@reduxjs/toolkit";
import { myxApi } from "../api/myxApi";
import { myxStoreParts, type MyxStoreOptions } from "./myxStore";
import type { ShellRootState } from "./shellReducer";

export interface CreateMyxStoreOptions<R extends ReducersMapObject>
  extends MyxStoreOptions {
  /** The app's own slices, mounted next to `shell`. */
  reducers: R;
  /** Middleware that runs before the defaults (the app's listeners). */
  prepend?: readonly Middleware[];
  /** Actions whose payloads the dev-only serializable check skips. */
  ignoredActions?: readonly string[];
}

/** The shared API cache, where every MyX store mounts it. */
interface ApiRootState {
  [myxApi.reducerPath]: ReturnType<typeof myxApi.reducer>;
}

/** The state of a MyX store: the shell, the API cache and the app's slices. */
export type MyxStoreState<R extends ReducersMapObject> = ShellRootState &
  ApiRootState &
  StateFromReducersMapObject<R>;

/** A MyX store: plain actions and thunks (the default middleware). */
export type MyxStore<R extends ReducersMapObject> = EnhancedStore<
  MyxStoreState<R>,
  UnknownAction
> & {
  dispatch: ThunkDispatch<MyxStoreState<R>, unknown, UnknownAction>;
};

/**
 * Builds a MyX app's store: the shell state (layout, preferences, settings)
 * restored from storage, saved when it changes and synced with the account,
 * the shared API cache and the app's slices.
 * Every app builds its store here, so the shell part is never copied.
 */
export function createMyxStore<R extends ReducersMapObject>({
  reducers,
  prepend = [],
  ignoredActions = [],
  ...options
}: CreateMyxStoreOptions<R>): MyxStore<R> {
  const parts = myxStoreParts(options);
  // Built from a plain reducer map: the generic app map is typed once, in
  // the return type, instead of through configureStore's inference.
  const reducerMap: ReducersMapObject = {
    ...reducers,
    ...parts.reducers,
    [myxApi.reducerPath]: myxApi.reducer,
  };
  const store = configureStore({
    reducer: combineReducers(reducerMap),
    // Shape-checked by each persisted slice's sanitize, not by the compiler.
    preloadedState: parts.preloadedState,
    middleware: (getDefault) =>
      getDefault({
        immutableCheck: parts.checks.immutableCheck,
        serializableCheck: {
          ...parts.checks.serializableCheck,
          ignoredActions: [...ignoredActions],
        },
      })
        .prepend(...prepend, parts.syncMiddleware as Middleware)
        // Typed for the shell and API state, which the map above mounts.
        .concat(
          parts.persistMiddleware as Middleware,
          myxApi.middleware as Middleware,
        ),
  });
  return store as unknown as MyxStore<R>;
}
