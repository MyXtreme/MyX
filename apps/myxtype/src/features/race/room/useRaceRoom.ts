import { useAppDispatch, useAppSelector } from "../../../store/hooks";
import {
  selectAttempt,
  selectStatus,
} from "../../session/state/sessionSlice";
import { useOnScreenKeyboard } from "../../session/touch/useOnScreenKeyboard";
import type { RoomEnd } from "./raceConnection";
import { selectIsOut, selectIsRacing, selectRaceRoom } from "./roomSlice";
import { enterAgain, leaveRoom } from "./roomThunks";

const ENDED: Record<
  RoomEnd | "started",
  { text: string; again: string | null }
> = {
  full: { text: "This room is full.", again: "Try again" },
  replaced: {
    text: "You opened this race in another tab.",
    again: "Race here instead",
  },
  started: { text: "The match went on without you.", again: "Find another" },
  gone: { text: "The match is gone.", again: "Find another" },
  "invalid-room": { text: "There is no room behind this link.", again: null },
  unreachable: { text: "Can't reach the race.", again: "Try again" },
};

/** What a live race room shows, from the door to the results. */
export function useRaceRoom() {
  const dispatch = useAppDispatch();
  const { visit, room, race, ended, connection } = useAppSelector(selectRaceRoom);
  const racing = useAppSelector(selectIsRacing);
  const out = useAppSelector(selectIsOut);
  const status = useAppSelector(selectStatus);
  const attempt = useAppSelector(selectAttempt);
  const keyboard = useOnScreenKeyboard();

  const raceOn = room !== null && room.race !== null;
  const typing = racing && status !== "finished";
  const finished = status === "finished";
  const source = race?.source ?? null;
  // A quick match that starts takes nobody in, and nobody back.
  const end = ended && ENDED[ended === "full" && visit?.quick ? "started" : ended];

  const notice = (): string | null => {
    if (ended) return null;
    if (!room) return "Opening the room";
    if (connection === "lost") return "Connection lost. Coming back";
    if (room.quick && room.phase === "countdown" && race?.racers.length === 1) {
      return "Nobody else is here right now.";
    }
    if (raceOn && !racing) return "A race is on. You are in the next one.";
    if (raceOn && finished) return "Waiting for the others to finish.";
    if (raceOn && out) return "You are out of this race.";
    if (raceOn) return null;
    // What they typed, now that it is over.
    if (room.places && source) {
      return source.author
        ? `From ${source.title} by ${source.author}`
        : `From ${source.title}`;
    }
    return !room.quick && room.players.length === 1
      ? "Send the link to your friends. Up to five can race."
      : null;
  };

  return {
    ended: end && {
      text: end.text,
      again: end.again && {
        label: end.again,
        onClick: () => dispatch(enterAgain()),
      },
      onLeave: () => dispatch(leaveRoom()),
    },
    notice: notice(),
    showLanes: room !== null,
    showText: typing && !ended,
    attempt,
    showResults: finished && !ended,
    showPanel: room !== null && !raceOn && !ended,
    touch: typing && keyboard.enabled ? { phone: keyboard.phone } : null,
    running: status === "running",
  };
}
