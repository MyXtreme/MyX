import { clamp, formatPercentOf100, formatWhole, ratio } from "@myx/utils";
import type { RaceRoomState } from "../roomSlice";
import type { RaceLane, RaceOn, RacePlace } from "../protocol";

export type LaneStatus =
  /** In the room, and in the next race. */
  "waiting" | RaceLane["status"];

/** One player's line: in the lobby, during a race and after it. */
export interface LaneRow {
  id: string;
  name: string;
  you: boolean;
  host: boolean;
  /** Dropped, and may still come back. */
  away: boolean;
  /** Has left since the race. */
  gone: boolean;
  /** An earlier run of somebody who isn't there. */
  recorded: boolean;
  /** 0 is the user's colour, 1 to 4 are the others'. */
  tone: number;
  status: LaneStatus;
  /** From the start (0) to the end (1) of the lane. */
  progress: number;
  /** From 1, once the race is over and for those who finished. */
  place: number | null;
  wpm: string | null;
  accuracy: string | null;
}

/** Everybody keeps their colour for as long as the list does. */
export function tonesOf(ids: readonly string[], you: string): Map<string, number> {
  const others = ids.filter((id) => id !== you);
  return new Map([[you, 0], ...others.map((id, i) => [id, i + 1] as const)]);
}

/**
 * How far along its lane somebody is. On a text that is the share they typed. A
 * timed race has no end to reach: there the one in front moves with the time,
 * and the others as far behind as their letters are.
 */
export function laneProgress(
  lane: RaceLane,
  { mode, text }: RaceOn,
  lanes: readonly RaceLane[],
  atMs: number,
): number {
  if (mode.completeOn === "textEnd") {
    return lane.status === "finished" ? 1 : ratio(lane.position, text.length);
  }
  const first = Math.max(...lanes.map(({ position }) => position));
  const time = clamp(ratio(atMs, mode.amount * 1000), 0, 1);
  return ratio(lane.position, first) * time;
}

/** The rows of a room, top to bottom; the fastest first once a race is over. */
export function laneRows({ room, race, lanes, lanesAtMs }: RaceRoomState): LaneRow[] {
  if (!room) return [];
  const racers = race?.racers ?? [];
  const inRace = new Set(racers.map(({ id }) => id));
  const waiting = room.players.filter(({ id }) => !inRace.has(id));
  const tones = tonesOf([...racers, ...waiting].map(({ id }) => id), room.you);
  const here = new Map(room.players.map(({ id, away }) => [id, away]));

  const row = (
    { id, name, recorded = false }: { id: string; name: string; recorded?: boolean },
    rest: Partial<LaneRow>,
  ): LaneRow => ({
    id,
    name,
    recorded,
    you: id === room.you,
    host: id === room.host,
    away: here.get(id) ?? false,
    gone: !recorded && !here.has(id),
    tone: tones.get(id) ?? 0,
    status: "waiting",
    progress: 0,
    place: null,
    wpm: null,
    accuracy: null,
    ...rest,
  });

  const timed = race?.mode.completeOn === "timeEnd";
  const best = Math.max(0, ...(room.places ?? []).map(({ wpm }) => wpm));
  /** All who finished a text got to its end; of a time it's the speed that tells. */
  const reached = (place: RacePlace): number => {
    if (timed) return ratio(place.wpm, best);
    if (place.place > 0) return 1;
    const lane = lanes.find(({ id }) => id === place.id);
    return race && lane ? laneProgress(lane, race, lanes, lanesAtMs) : 0;
  };
  const placed = (place: RacePlace) =>
    row(place, {
      status: place.place > 0 ? "finished" : "out",
      progress: reached(place),
      place: place.place || null,
      wpm: formatWhole(place.wpm),
      accuracy: formatPercentOf100(place.accuracy),
    });
  const running = (on: RaceOn) =>
    on.racers.map((racer, i) => {
      const lane = lanes[i];
      return row(racer, {
        status: lane.status,
        progress: laneProgress(lane, on, lanes, lanesAtMs),
        wpm: lane.position > 0 ? formatWhole(lane.wpm) : null,
      });
    });

  const shown = room.race ? running(room.race) : (room.places ?? []).map(placed);
  const ids = new Set(shown.map(({ id }) => id));
  return [
    ...shown,
    ...room.players.filter(({ id }) => !ids.has(id)).map((seat) => row(seat, {})),
  ];
}
