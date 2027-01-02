import {
  PERFORMANCE_THRESHOLDS,
  generateText,
  type TypingConfiguration,
} from "@myx/typing-core";
import { myxApi } from "@myx/shell";
import { typingApi } from "../../../store/api";
import type { AppThunk, RootState } from "../../../store/store";
import { raceModeOf, sameRaceMode } from "../../race/raceMode";
import { passageReady, passageRequested, textChanged } from "./sessionSlice";

/** A passage for this configuration: exact words for word tests. */
export const textFor = (config: TypingConfiguration, exactWords = true) =>
  generateText({
    ...config.difficulty,
    wordCount:
      exactWords && config.completeOn === "textEnd" ? config.wordRange : null,
  });

/** Generates a passage when the session has none (new test, next). */
export const ensureText = (): AppThunk => (dispatch, getState) => {
  const { session } = getState();
  if (session.session.body.text !== null || session.passageOnItsWay) return;
  dispatch(regenerateText());
};

/** A new passage for the current configuration (settings changed). */
export const regenerateText = (): AppThunk => (dispatch, getState) => {
  const { session, typingPrefs } = getState();
  if (session.activity === "compete") void dispatch(requestPassage());
  else dispatch(passageReady({ text: textFor(typingPrefs.config), ticket: null }));
};

/**
 * A race's passage comes from the server with a ticket. Without one (signed
 * out, no connection) the race is still there to type, but it doesn't rank.
 */
const requestPassage =
  (): AppThunk<Promise<void>> => async (dispatch, getState) => {
    dispatch(passageRequested());
    const before = getState();
    const { config } = before.typingPrefs;
    const user = myxApi.endpoints.getMe.select()(before).data;
    const { data: ticket } = user
      ? await dispatch(
          typingApi.endpoints.createTicket.initiate(raceModeOf(config), {
            track: false,
          }),
        )
      : {};

    // Another test, other settings or a later request may have come first.
    const { session, typingPrefs } = getState();
    if (
      !session.passageOnItsWay ||
      session.attempt !== before.session.attempt ||
      !sameRaceMode(raceModeOf(typingPrefs.config), raceModeOf(config))
    ) {
      return;
    }
    dispatch(
      passageReady(
        ticket
          ? { text: shownPart(ticket.text, config), ticket }
          : { text: textFor(config), ticket: null },
      ),
    );
  };

/** A word test shows its whole passage, a timed one starts with a part. */
export const shownPart = (passage: string, config: TypingConfiguration) =>
  config.completeOn === "textEnd" ? passage : extended(passage, 0);

/** The passage up to a chunk of words past `length`. */
function extended(passage: string, length: number): string {
  let end = length;
  for (let i = 0; i < PERFORMANCE_THRESHOLDS.INIT_RENDER_TEXT_LENGTH; i++) {
    const space = passage.indexOf(" ", end);
    if (space === -1) return passage;
    end = space + 1;
  }
  return passage.slice(0, end);
}

/** Timed tests never run out of text: more words are appended. */
export const extendText = (): AppThunk => (dispatch, getState) => {
  const { session, typingPrefs } = getState();
  const current = session.session.body.text ?? "";
  // A ranked run may only have the words of its ticket.
  dispatch(
    textChanged(
      session.ticket
        ? extended(session.ticket.text, current.length)
        : current + textFor(typingPrefs.config, false),
    ),
  );
};

/**
 * Settings that change which passage fits the test. Compared by value: synced
 * preferences are new objects even when nothing in them changed.
 */
export const textConfigChanged = (
  previous: TypingConfiguration,
  next: TypingConfiguration,
) =>
  previous.completeOn !== next.completeOn ||
  previous.wordRange !== next.wordRange ||
  previous.difficulty.punctuation !== next.difficulty.punctuation ||
  previous.difficulty.numbers !== next.difficulty.numbers ||
  previous.difficulty.uppercase !== next.difficulty.uppercase;

/** Whether the passage has to go: a ticket is also for one duration. */
export const needsNewPassage = (previous: RootState, next: RootState) =>
  previous.session.activity !== next.session.activity ||
  (next.session.activity === "compete"
    ? !sameRaceMode(
        raceModeOf(previous.typingPrefs.config),
        raceModeOf(next.typingPrefs.config),
      )
    : textConfigChanged(previous.typingPrefs.config, next.typingPrefs.config));
