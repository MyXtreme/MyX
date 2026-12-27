import { createAction } from "@reduxjs/toolkit";
import type { PreferenceKey } from "../api/myxApi";

/**
 * The account's saved documents, by storage key, replace this device's. Each
 * persisted slice takes its own key and sanitizes it: another version of the
 * app may have written it.
 */
export const preferencesHydrated = createAction<
  Partial<Record<PreferenceKey, unknown>>
>("shell/preferencesHydrated");
