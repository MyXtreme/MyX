import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import {
  DEFAULT_TYPING_SESSION,
  createEmptySession,
  type TypingActivity,
  type TypingConfiguration,
  type TypingEngagement,
  type TypingSession,
  type TypingStatus,
} from "@myx/typing-core";

/** What a race is typed with; the server checks the two together. */
export interface RunTicket {
  /** null for a guest in a live race: their run isn't stored. */
  id: string | null;
  /** The whole passage; a timed run shows it in parts. */
  text: string;
}

export interface SessionState {
  activity: TypingActivity;
  status: TypingStatus;
  engagement: TypingEngagement;
  session: TypingSession;
  /** Goes up with every reset, so the screen can start the next test clean. */
  attempt: number;
  /** The server was asked for the passage; until it comes there is no text. */
  passageOnItsWay: boolean;
  /** Came with the passage; null when the run doesn't rank. */
  ticket: RunTicket | null;
}

const initialState: SessionState = {
  activity: "measure",
  status: "idle",
  engagement: "passive",
  session: DEFAULT_TYPING_SESSION,
  attempt: 0,
  passageOnItsWay: false,
  ticket: null,
};

/** The current run: its lifecycle and, once finished, its record. */
export const sessionSlice = createSlice({
  name: "session",
  initialState,
  reducers: {
    /** The first key of a run was typed. */
    sessionStarted(state) {
      state.status = "running";
    },
    /** The run ended; the recorder handed over the finished record. */
    sessionFinished(state, action: PayloadAction<TypingSession>) {
      state.session = action.payload;
      state.status = "finished";
    },
    /**
     * Back to a fresh run: the same text again (retry) or a new one. A run
     * still going is dropped. A race always gets a new one: its passage
     * counts once.
     */
    sessionReset(
      state,
      action: PayloadAction<{
        keepText: boolean;
        configuration: TypingConfiguration;
      }>,
    ) {
      const { keepText, configuration } = action.payload;
      const text =
        keepText && state.activity !== "compete"
          ? state.session.body.text
          : null;
      state.session = createEmptySession(configuration, text);
      state.status = "idle";
      state.attempt += 1;
      state.passageOnItsWay = false;
      state.ticket = null;
    },
    /** The passage has to come from the server; the old one is gone. */
    passageRequested(state) {
      state.session.body.text = null;
      state.passageOnItsWay = true;
      state.ticket = null;
    },
    /** A new passage, with its ticket if the run ranks. */
    passageReady(
      state,
      { payload }: PayloadAction<{ text: string; ticket: RunTicket | null }>,
    ) {
      state.session.body.text = payload.text;
      state.passageOnItsWay = false;
      state.ticket = payload.ticket;
    },
    /** The same passage, longer. */
    textChanged(state, action: PayloadAction<string>) {
      state.session.body.text = action.payload;
    },
    engagementChanged(state, action: PayloadAction<TypingEngagement>) {
      state.engagement = action.payload;
    },
    activityChanged(state, action: PayloadAction<TypingActivity>) {
      state.activity = action.payload;
    },
  },
});

export const {
  sessionStarted,
  sessionFinished,
  sessionReset,
  passageRequested,
  passageReady,
  textChanged,
  engagementChanged,
  activityChanged,
} = sessionSlice.actions;

interface WithSession {
  session: SessionState;
}
export const selectStatus = (state: WithSession) => state.session.status;
export const selectSession = (state: WithSession) => state.session.session;
export const selectSessionText = (state: WithSession) =>
  state.session.session.body.text;
export const selectAttempt = (state: WithSession) => state.session.attempt;
export const selectActivity = (state: WithSession) => state.session.activity;
export const selectTicket = (state: WithSession) => state.session.ticket;
