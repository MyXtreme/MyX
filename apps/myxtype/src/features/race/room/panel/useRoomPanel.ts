import { useTransientFlag } from "@myx/hooks";
import { useAppDispatch, useAppSelector } from "../../../../store/hooks";
import {
  DIFFICULTY_LABELS,
  activityDefinition,
} from "../../../activities/activities";
import {
  selectCustomLengths,
  selectTypingConfig,
} from "../../../session/preferences/typingPrefsSlice";
import type { RoomSetup } from "../protocol";
import { roomLink } from "../roomLink";
import { selectRaceRoom } from "../roomSlice";
import { leaveRoom, tellRoom } from "../roomThunks";
import { useSecondsUntil } from "../text/useSecondsUntil";
import { setupChoice, setupGroups, setupLabel, withChoice } from "./setupOptions";

const COPIED_MS = 2000;

/**
 * What to do in a room while no race is on: bring friends in, choose the next
 * race and start it. In a private room that is up to the host; a quick match
 * starts by itself, and has a next one.
 */
export function useRoomPanel() {
  const dispatch = useAppDispatch();
  const own = useAppSelector(selectTypingConfig);
  const custom = useAppSelector(selectCustomLengths);
  const { visit, room, clockAheadMs } = useAppSelector(selectRaceRoom);
  const [copied, showCopied] = useTransientFlag(COPIED_MS);
  const startsAt = room?.startsAt
    ? Date.parse(room.startsAt) - clockAheadMs
    : null;
  const startsIn = useSecondsUntil(startsAt);
  if (!room) return null;

  const { setup, players, quick, host, phase } = room;
  const isHost = host === room.you;
  const hostName = players.find(({ id }) => id === host)?.name ?? "";
  const raced = room.places !== null;
  const choose = (next: RoomSetup) => tellRoom({ type: "setup", setup: next });
  const link = visit?.code ? roomLink(visit.code, window.location) : null;

  const waitingFor = (): string | null => {
    if (quick) {
      if (startsIn === null) return null;
      return players.length > 1
        ? `The race starts in ${startsIn} s.`
        : `Looking for somebody to race. It starts in ${startsIn} s.`;
    }
    return isHost ? null : `${hostName} starts the race.`;
  };

  return {
    invite: link && {
      link,
      copied,
      onCopy: () => void navigator.clipboard.writeText(link).then(showCopied),
    },
    /** null for everybody but the host. */
    choices: isHost
      ? {
          length: {
            value: setupChoice(setup),
            groups: setupGroups(setup, own, custom),
            onChange: (choice: ReturnType<typeof setupChoice>) =>
              choose(withChoice(setup, choice)),
          },
          // A quote is typed as it was written.
          modifiers:
            setup.quote === ""
              ? activityDefinition("compete").difficulty.map((key) => ({
                  key,
                  label: DIFFICULTY_LABELS[key],
                  on: setup.mode.difficulty[key],
                  onToggle: () =>
                    choose({
                      ...setup,
                      mode: {
                        ...setup.mode,
                        difficulty: {
                          ...setup.mode.difficulty,
                          [key]: !setup.mode.difficulty[key],
                        },
                      },
                    }),
                }))
              : [],
        }
      : null,
    label: quick ? null : setupLabel(setup),
    waitingFor: waitingFor(),
    start: isHost
      ? {
          label: raced ? "Next race" : "Start the race",
          onClick: () => tellRoom({ type: "start" }),
        }
      : null,
    next:
      quick && phase === "over"
        ? { label: "Next match", onClick: () => tellRoom({ type: "next" }) }
        : null,
    onLeave: () => dispatch(leaveRoom()),
  };
}
