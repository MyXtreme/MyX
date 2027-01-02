import { accountClosed, settingsClosed, type ApiError } from "@myx/shell";
import type { TypingConfiguration } from "@myx/typing-core";
import { typingApi } from "../../../store/api";
import type { AppThunk } from "../../../store/store";
import { runClosed } from "../../history/historySlice";
import {
  activityChanged,
  passageReady,
  sessionReset,
} from "../../session/state/sessionSlice";
import { shownPart } from "../../session/state/textThunks";
import { leaderboardClosed } from "../leaderboardSlice";
import type { RaceLane, RaceOn, RoomHears, RoomState } from "./protocol";
import {
  openRaceConnection,
  type RaceConnection,
  type TicketAnswer,
} from "./raceConnection";
import { hashOfRoom, roomInHash } from "./roomLink";
import { ownClock } from "./serverClock";
import {
  clockCompared,
  connectionLost,
  lanesMoved,
  roomChanged,
  roomEnded,
  roomEntered,
  roomLeft,
  roomNamed,
  selectRaceStart,
  type RoomVisit,
} from "./roomSlice";

/**
 * The connection to the room the user is in: one at most. It is not state; all
 * it brings lands in the roomSlice.
 */
let connection: RaceConnection | null = null;

/** The address bar shows the way into a private room, and nothing otherwise. */
function showInAddressBar(code: string | null) {
  const { hash, pathname, search } = window.location;
  if (code === null && roomInHash(hash) === null) return;
  window.history.replaceState(
    null,
    "",
    pathname + search + (code === null ? "" : hashOfRoom(code)),
  );
}

/** Takes the user into a room. A room they are in already is left. */
export const enterRoom =
  (visit: RoomVisit): AppThunk =>
  (dispatch) => {
    connection?.close();
    dispatch(roomEntered(visit));
    dispatch(clockCompared(ownClock())); // until the server has told its own
    showInAddressBar(visit.code);
    dispatch(activityChanged("compete"));
    dispatch(clearSession());
    connection = openRaceConnection({
      getTicket: () => dispatch(getTicket()),
      reopens: !visit.quick,
      onState: (state) => dispatch(roomTold(state)),
      onProgress: (lanes) => dispatch(moveLanes(lanes)),
      onClock: (aheadMs) => dispatch(clockCompared(aheadMs)),
      onLost: () => dispatch(connectionLost()),
      onEnd: (reason) => dispatch(roomEnded(reason)),
    });
  };

/** Back to tests of the user's own. */
export const leaveRoom = (): AppThunk => (dispatch) => {
  connection?.close();
  connection = null;
  showInAddressBar(null);
  dispatch(roomLeft());
  dispatch(clearSession());
};

/** The same again, after something went wrong. */
export const enterAgain = (): AppThunk => (dispatch, getState) => {
  const { visit } = getState().raceRoom;
  if (visit) dispatch(enterRoom(visit));
};

/** What the host decides, or the wish for another quick match. */
export const tellRoom = (message: RoomHears) => connection?.send(message);

/** A key of the race that is on, this long after its start. */
export const typeInRoom = (key: string, atMs: number) =>
  connection?.type(key, atMs);

/** Sends the last keys at once: the others are waiting for them. */
export const finishInRoom = () => connection?.flush();

const getTicket =
  (): AppThunk<Promise<TicketAnswer>> => async (dispatch, getState) => {
    const { visit } = getState().raceRoom;
    if (!visit) return null;
    const { quick, code } = visit;
    const { data: ticket, error } = await dispatch(
      typingApi.endpoints.createRaceTicket.initiate(
        quick ? { quick } : { room: code ?? undefined },
        { track: false },
      ),
    );
    if (ticket) {
      if (ticket.room !== "") {
        dispatch(roomNamed(ticket.room));
        showInAddressBar(ticket.room);
      }
      return ticket;
    }
    const answer = (error as { data?: Partial<ApiError> } | undefined)?.data;
    return answer?.code === "invalid-room" ? { refused: "invalid-room" } : null;
  };

/** The room has changed; a race may have begun or ended with it. */
const roomTold =
  (room: RoomState): AppThunk =>
  (dispatch, getState) => {
    const before = getState().raceRoom.room?.race ?? null;
    dispatch(roomChanged(room));
    if (room.race && room.race.startAt !== before?.startAt) {
      dispatch(beginRace(room, room.race));
    } else if (!room.race && before) {
      dispatch(endRace());
    }
  };

const moveLanes =
  (lanes: RaceLane[]): AppThunk =>
  (dispatch, getState) => {
    const startAt = selectRaceStart(getState());
    if (startAt === null) return;
    dispatch(lanesMoved({ lanes, atMs: performance.now() - startAt }));
  };

/** The race's own length and modifiers, whatever the user's settings say. */
const configOf = (
  { mode }: RaceOn,
  own: TypingConfiguration,
): TypingConfiguration => ({
  ...own,
  completeOn: mode.completeOn,
  difficulty: mode.difficulty,
  [mode.completeOn === "timeEnd" ? "duration" : "wordRange"]: mode.amount,
});

const beginRace =
  (room: RoomState, race: RaceOn): AppThunk =>
  (dispatch, getState) => {
    // Whatever the player had open: now they have to type.
    dispatch(settingsClosed());
    dispatch(accountClosed());
    dispatch(leaderboardClosed());
    dispatch(runClosed());

    connection?.beginRace();
    const configuration = configOf(race, getState().typingPrefs.config);
    dispatch(sessionReset({ keepText: false, configuration }));
    if (!race.racers.some(({ id }) => id === room.you)) return; // watches
    dispatch(
      passageReady({
        text: shownPart(race.text, configuration),
        ticket: { id: room.ticket || null, text: race.text },
      }),
    );
  };

/** A run that got to its end stays on screen; any other is dropped. */
const endRace = (): AppThunk => (dispatch, getState) => {
  if (getState().session.status !== "finished") dispatch(clearSession());
};

const clearSession = (): AppThunk => (dispatch, getState) => {
  const { config: configuration } = getState().typingPrefs;
  dispatch(sessionReset({ keepText: false, configuration }));
};
