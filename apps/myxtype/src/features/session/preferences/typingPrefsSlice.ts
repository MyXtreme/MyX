import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { preferencesHydrated } from "@myx/shell";
import {
  DEFAULT_RESULTS_CONFIGURATION,
  DEFAULT_TYPING_CONFIG,
  SPEED_METRIC_IDS,
  TEST_LENGTHS,
  type ActiveSpeedMetrics,
  type ResultsConfiguration,
  type TypingConfiguration,
} from "@myx/typing-core";
import {
  DEFAULT_PROGRESS_STYLE,
  sanitizeProgressStyle,
  type ProgressStyle,
} from "../progress/progressStyle";
import { RESTART_KEYS, type RestartKey } from "../restart/restartKey";

/**
 * How the caret travels between characters, quickest first.
 * instant: no animation. glide: a short slide within a line, a line change
 * snaps. flow: a slightly longer slide everywhere, a line change included.
 * Fast typists suit instant, slow ones flow.
 */
export const CARET_MOTIONS = ["instant", "glide", "flow"] as const;
export type CaretMotion = (typeof CARET_MOTIONS)[number];
/** 3: the typed line above the caret's, then the next. 2: caret line on top. */
export type VisibleLines = 2 | 3;
/** The test text's size, smallest first (see session/text/fontSizes.ts). */
export const FONT_SIZES = ["small", "medium", "large", "xlarge"] as const;
export type FontSize = (typeof FONT_SIZES)[number];

/** How the live text looks; never part of a session record. */
export interface TypingAppearance {
  caretMotion: CaretMotion;
  visibleLines: VisibleLines;
  fontSize: FontSize;
  /** The same on a phone, chosen there (see session/text/useFontSize.ts). */
  smallScreenFontSize: FontSize;
  /** The underline cue on the starting line when the screen turns idle. */
  startLineCue: boolean;
  /** How the time or words left are shown while typing. */
  progress: ProgressStyle;
}

export const DEFAULT_TYPING_APPEARANCE: TypingAppearance = {
  caretMotion: "glide",
  visibleLines: 3,
  fontSize: "large",
  smallScreenFontSize: "small",
  startLineCue: true,
  progress: DEFAULT_PROGRESS_STYLE,
};

/** Where these preferences are saved, on this device and in the account. */
export const TYPING_PREFS_KEY = "myxtype.typingPrefs";

type SpeedWindows = ResultsConfiguration["speed"]["windows"];

/** A time and a word count of the user's own, offered beside the usual ones. */
export type CustomLengths = Record<keyof typeof TEST_LENGTHS, number | null>;

/** Typing preferences kept between visits. */
export interface TypingPrefsState {
  config: TypingConfiguration;
  customLengths: CustomLengths;
  results: ResultsConfiguration;
  appearance: TypingAppearance;
  /** Drops a running test. */
  restartKey: RestartKey;
  /** In a live race: the others' carets in the text. */
  rivalCarets: boolean;
}

export const DEFAULT_TYPING_PREFS: TypingPrefsState = {
  config: DEFAULT_TYPING_CONFIG,
  customLengths: { duration: null, wordRange: null },
  results: DEFAULT_RESULTS_CONFIGURATION,
  appearance: DEFAULT_TYPING_APPEARANCE,
  restartKey: "Tab",
  rivalCarets: true,
};

const COMPLETE_ON = { duration: "timeEnd", wordRange: "textEnd" } as const;

export const typingPrefsSlice = createSlice({
  name: "typingPrefs",
  initialState: DEFAULT_TYPING_PREFS,
  reducers: {
    /** A timed test of this many seconds. */
    durationChosen(state, action: PayloadAction<number>) {
      state.config.duration = action.payload;
      state.config.completeOn = "timeEnd";
    },
    /** A test that ends after this many words. */
    wordRangeChosen(state, action: PayloadAction<number>) {
      state.config.wordRange = action.payload;
      state.config.completeOn = "textEnd";
    },
    /**
     * The user's own time or word count, and right away a test of that length.
     * null takes it back, and the test with it.
     */
    customLengthChanged(
      state,
      { payload }: PayloadAction<{ of: keyof CustomLengths; length: number | null }>,
    ) {
      const { of, length } = payload;
      if (length !== null) {
        state.config[of] = length;
        state.config.completeOn = COMPLETE_ON[of];
      } else if (state.config[of] === state.customLengths[of]) {
        state.config[of] = DEFAULT_TYPING_CONFIG[of];
      }
      state.customLengths[of] = length;
    },
    difficultyChanged(
      state,
      action: PayloadAction<TypingConfiguration["difficulty"]>,
    ) {
      state.config.difficulty = action.payload;
    },
    caretMotionChanged(state, action: PayloadAction<CaretMotion>) {
      state.appearance.caretMotion = action.payload;
    },
    visibleLinesChanged(state, action: PayloadAction<VisibleLines>) {
      state.appearance.visibleLines = action.payload;
    },
    fontSizeChanged(state, action: PayloadAction<FontSize>) {
      state.appearance.fontSize = action.payload;
    },
    smallScreenFontSizeChanged(state, action: PayloadAction<FontSize>) {
      state.appearance.smallScreenFontSize = action.payload;
    },
    startLineCueChanged(state, action: PayloadAction<boolean>) {
      state.appearance.startLineCue = action.payload;
    },
    progressStyleChanged(state, action: PayloadAction<ProgressStyle>) {
      state.appearance.progress = action.payload;
    },
    restartKeyChanged(state, action: PayloadAction<RestartKey>) {
      state.restartKey = action.payload;
    },
    rivalCaretsChanged(state, action: PayloadAction<boolean>) {
      state.rivalCarets = action.payload;
    },
    /** The rolling and burst speed windows, in seconds. */
    speedWindowsChanged(state, action: PayloadAction<Partial<SpeedWindows>>) {
      Object.assign(state.results.speed.windows, action.payload);
    },
    /** Which speed lines the result graph shows (1 to 3). */
    speedLinesChanged(state, action: PayloadAction<ActiveSpeedMetrics>) {
      // Immer drafts are mutable; the readonly tuple is stored as is.
      state.results.speed.visible =
        action.payload as typeof state.results.speed.visible;
    },
  },
  extraReducers: (builder) => {
    builder.addCase(preferencesHydrated, (state, { payload }) =>
      TYPING_PREFS_KEY in payload
        ? sanitizeTypingPrefs(payload[TYPING_PREFS_KEY])
        : state,
    );
  },
});

export const {
  durationChosen,
  wordRangeChosen,
  customLengthChanged,
  difficultyChanged,
  speedLinesChanged,
  caretMotionChanged,
  visibleLinesChanged,
  fontSizeChanged,
  smallScreenFontSizeChanged,
  startLineCueChanged,
  progressStyleChanged,
  restartKeyChanged,
  rivalCaretsChanged,
  speedWindowsChanged,
} = typingPrefsSlice.actions;

interface WithPrefs {
  typingPrefs: TypingPrefsState;
}
export const selectTypingConfig = (state: WithPrefs) => state.typingPrefs.config;
export const selectCustomLengths = (state: WithPrefs) =>
  state.typingPrefs.customLengths;
export const selectResultsConfig = (state: WithPrefs) =>
  state.typingPrefs.results;
export const selectTypingAppearance = (state: WithPrefs) =>
  state.typingPrefs.appearance;
export const selectRestartKey = (state: WithPrefs) =>
  state.typingPrefs.restartKey;

export const selectRivalCarets = (state: WithPrefs) =>
  state.typingPrefs.rivalCarets;

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null;
const pick = <T>(value: unknown, fallback: T, valid: (v: unknown) => boolean) =>
  valid(value) ? (value as T) : fallback;
const isBool = (v: unknown) => typeof v === "boolean";
const isFontSize = (v: unknown) =>
  (FONT_SIZES as readonly unknown[]).includes(v);
const isPositive = (v: unknown) => typeof v === "number" && v > 0;
const isLength = (of: keyof CustomLengths) => (v: unknown) =>
  Number.isInteger(v) &&
  TEST_LENGTHS[of].min <= (v as number) &&
  (v as number) <= TEST_LENGTHS[of].max;

/** Restores saved preferences, field by field, falling back to defaults. */
export function sanitizeTypingPrefs(saved: unknown): TypingPrefsState {
  const prefs = isRecord(saved) ? saved : {};
  const config = isRecord(prefs.config) ? prefs.config : {};
  const custom = isRecord(prefs.customLengths) ? prefs.customLengths : {};
  const difficulty = isRecord(config.difficulty) ? config.difficulty : {};
  const results = isRecord(prefs.results) ? prefs.results : {};
  const speed = isRecord(results.speed) ? results.speed : {};
  const appearance = isRecord(prefs.appearance) ? prefs.appearance : {};
  const windows = isRecord(speed.windows) ? speed.windows : {};
  const base = DEFAULT_TYPING_PREFS;
  const visible = Array.isArray(speed.visible) ? speed.visible : [];
  const validVisible =
    visible.length >= 1 &&
    visible.length <= 3 &&
    visible.every((id) => (SPEED_METRIC_IDS as unknown[]).includes(id));

  return {
    config: {
      duration: pick(config.duration, base.config.duration, isLength("duration")),
      wordRange: pick(
        config.wordRange,
        base.config.wordRange,
        isLength("wordRange"),
      ),
      completeOn: pick(
        config.completeOn,
        base.config.completeOn,
        (v) => v === "timeEnd" || v === "textEnd",
      ),
      caretAnimation: pick(
        config.caretAnimation,
        base.config.caretAnimation,
        isBool,
      ),
      difficulty: {
        punctuation: pick(
          difficulty.punctuation,
          base.config.difficulty.punctuation,
          isBool,
        ),
        numbers: pick(difficulty.numbers, base.config.difficulty.numbers, isBool),
        uppercase: pick(
          difficulty.uppercase,
          base.config.difficulty.uppercase,
          isBool,
        ),
      },
    },
    customLengths: {
      duration: pick(custom.duration, null, isLength("duration")),
      wordRange: pick(custom.wordRange, null, isLength("wordRange")),
    },
    results: {
      speed: {
        visible: validVisible
          ? (visible as unknown as ActiveSpeedMetrics)
          : base.results.speed.visible,
        windows: {
          rollingWindowSec: pick(
            windows.rollingWindowSec,
            base.results.speed.windows.rollingWindowSec,
            isPositive,
          ),
          burstWindowSec: pick(
            windows.burstWindowSec,
            base.results.speed.windows.burstWindowSec,
            isPositive,
          ),
        },
      },
    },
    appearance: {
      caretMotion: pick(
        // "smooth" was glide's earlier name.
        appearance.caretMotion === "smooth" ? "glide" : appearance.caretMotion,
        base.appearance.caretMotion,
        (v) => (CARET_MOTIONS as readonly unknown[]).includes(v),
      ),
      visibleLines: pick(
        appearance.visibleLines,
        base.appearance.visibleLines,
        (v) => v === 2 || v === 3,
      ),
      fontSize: pick(
        appearance.fontSize,
        base.appearance.fontSize,
        isFontSize,
      ),
      smallScreenFontSize: pick(
        appearance.smallScreenFontSize,
        base.appearance.smallScreenFontSize,
        isFontSize,
      ),
      startLineCue: pick(
        appearance.startLineCue,
        base.appearance.startLineCue,
        isBool,
      ),
      progress: sanitizeProgressStyle(appearance.progress),
    },
    restartKey: pick(prefs.restartKey, base.restartKey, (v) =>
      (RESTART_KEYS as readonly unknown[]).includes(v),
    ),
    rivalCarets: pick(prefs.rivalCarets, base.rivalCarets, isBool),
  };
}
