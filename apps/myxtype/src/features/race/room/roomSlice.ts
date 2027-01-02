import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { RoomEnd } from "./raceConnection";
import type { RaceLane, RaceOn, RoomState } from "./protocol";

/** Where a player wants to go: a friend's room, a new one, or a quick match. */
export interface RoomVisit {
  quick: boolean;
  /** null for a new room until the server has given it one. */
  code: string | null;
}

export interface RaceRoomState {
  /** null outside of any room. */
  visit: RoomVisit | null;
  connection: "connecting" | "open" | "lost";
  /** Why the player isn't in the room, or no longer. */
  ended: RoomEnd | null;
  /** The newest state the room sent. */
  room: RoomState | null;
  /** The race that is on, or the last one: its lanes stay on screen. */
  race: RaceOn | null;
  /** How far everybody is, in the order of race.racers. */
  lanes: RaceLane[];
  /** How long the race had been on then. */
  lanesAtMs: number;
  /** What to add to performance.now() for the server's time. */
  clockAheadMs: number;
}

const initialState: RaceRoomState = {
  visit: null,
  connection: "connecting",
  ended: null,
  room: null,
  race: null,
  lanes: [],
  lanesAtMs: 0,
  clockAheadMs: 0,
};

const lanesOf = (race: RaceOn): RaceLane[] =>
  race.racers.map(({ id }) => ({ id, status: "typing", position: 0, wpm: 0 }));

/** The live race room the user is in. The server owns it: this is a copy. */
export const roomSlice = createSlice({
  name: "raceRoom",
  initialState,
  reducers: {
    roomEntered(_state, { payload }: PayloadAction<RoomVisit>) {
      return { ...initialState, visit: payload };
    },
    /** The server gave the room its code. */
    roomNamed(state, { payload }: PayloadAction<string>) {
      if (state.visit) state.visit.code = payload;
    },
    roomChanged(state, { payload }: PayloadAction<RoomState>) {
      if (payload.race && payload.race.startAt !== state.race?.startAt) {
        state.race = payload.race;
        state.lanes = lanesOf(payload.race);
        state.lanesAtMs = 0;
      }
      state.room = payload;
      state.connection = "open";
    },
    lanesMoved(
      state,
      { payload }: PayloadAction<{ lanes: RaceLane[]; atMs: number }>,
    ) {
      state.lanes = payload.lanes;
      state.lanesAtMs = payload.atMs;
    },
    clockCompared(state, { payload }: PayloadAction<number>) {
      state.clockAheadMs = payload;
    },
    connectionLost(state) {
      state.connection = "lost";
    },
    roomEnded(state, { payload }: PayloadAction<RoomEnd>) {
      state.ended = payload;
    },
    roomLeft: () => initialState,
  },
});

export const {
  roomEntered,
  roomNamed,
  roomChanged,
  lanesMoved,
  clockCompared,
  connectionLost,
  roomEnded,
  roomLeft,
} = roomSlice.actions;

interface WithRoom {
  raceRoom: RaceRoomState;
}
export const selectRaceRoom = (state: WithRoom) => state.raceRoom;
export const selectInRoom = (state: WithRoom) => state.raceRoom.visit !== null;
/** Whether this player has a lane in the race that is on. */
export const selectIsRacing = ({ raceRoom: { room } }: WithRoom) =>
  room?.race?.racers.some(({ id }) => id === room.you) ?? false;
/** Whether the server has taken this player out: too long away, or too slow. */
export const selectIsOut = ({ raceRoom: { room, lanes } }: WithRoom) =>
  lanes.some(({ id, status }) => id === room?.you && status === "out");
/** When the race that is on starts or started, by performance.now(). */
export const selectRaceStart = ({
  raceRoom: { room, clockAheadMs },
}: WithRoom): number | null =>
  room?.race ? Date.parse(room.race.startAt) - clockAheadMs : null;
