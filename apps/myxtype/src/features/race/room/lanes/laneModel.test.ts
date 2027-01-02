import { describe, expect, it } from "vitest";
import { raceOn, roomState } from "../../../../app/__tests__/fakeSocket";
import type { RaceLane } from "../protocol";
import { roomSlice, type RaceRoomState } from "../roomSlice";
import { laneProgress, laneRows } from "./laneModel";

const lane = (id: string, position: number, changes: Partial<RaceLane> = {}) => ({
  id,
  status: "typing" as const,
  position,
  wpm: 40,
  ...changes,
});
const empty = roomSlice.getInitialState();
const room = (changes: Partial<RaceRoomState>): RaceRoomState => ({
  ...empty,
  ...changes,
});
const PLAYERS = [
  { id: "ada", name: "ada", away: false },
  { id: "you", name: "Iks", away: false },
  { id: "bob", name: "bob", away: true },
];

describe("laneRows", () => {
  it("shows who is there before a race", () => {
    const rows = laneRows(room({ room: roomState({ players: PLAYERS, host: "ada" }) }));
    expect(rows.map(({ id, tone, host, you, away, status }) => [id, tone, host, you, away, status])).toEqual([
      ["ada", 1, true, false, false, "waiting"],
      ["you", 0, false, true, false, "waiting"],
      ["bob", 2, false, false, true, "waiting"],
    ]);
  });

  it("shows how far the racers are, and who only watches", () => {
    const race = raceOn("the fox jumps", 0, [
      { id: "you", name: "Iks" },
      { id: "r1", name: "kim", recorded: true },
      { id: "left", name: "lee" },
    ]);
    const rows = laneRows(
      room({
        room: roomState({ phase: "racing", race, players: PLAYERS.slice(0, 2) }),
        race,
        lanes: [lane("you", 0), lane("r1", 13, { status: "finished" }), lane("left", 6, { status: "out" })],
      }),
    );
    expect(rows.map(({ id, status, progress, wpm, recorded, gone }) => [id, status, progress, wpm, recorded, gone])).toEqual([
      ["you", "typing", 0, null, false, false],
      ["r1", "finished", 1, "40", true, false],
      ["left", "out", 6 / 13, "40", false, true],
      ["ada", "waiting", 0, null, false, false],
    ]);
  });

  it("puts the fastest first once it is over, in the same colours", () => {
    const race = raceOn("the fox", 0, [
      { id: "you", name: "Iks" },
      { id: "bob", name: "bob" },
      { id: "ada", name: "ada" },
    ]);
    const place = (id: string, n: number, wpm: number) => ({
      id, name: id, recorded: false, place: n, wpm, accuracy: 97.5,
    });
    const over = {
      room: roomState({
        players: [...PLAYERS, { id: "new", name: "new", away: false }],
        places: [place("ada", 1, 80), place("you", 2, 60), place("bob", 0, 20)],
      }),
      race,
      lanes: [lane("you", 7), lane("bob", 2, { status: "out" }), lane("ada", 7)],
    };
    const short = (rows: ReturnType<typeof laneRows>) =>
      rows.map(({ id, place, tone, progress, wpm, status }) => [id, place, tone, progress, wpm, status]);
    expect(short(laneRows(room(over)))).toEqual([
      ["ada", 1, 2, 1, "80", "finished"],
      ["you", 2, 0, 1, "60", "finished"],
      ["bob", null, 1, 2 / 7, "20", "out"],
      ["new", null, 3, 0, null, "waiting"],
    ]);
    // Of a timed race the speeds tell, as everybody gets to its end.
    const timed = raceOn("the fox", 0, race.racers, {
      mode: { ...race.mode, completeOn: "timeEnd", amount: 15 },
    });
    expect(laneRows(room({ ...over, race: timed })).map(({ progress }) => progress)).toEqual([1, 0.75, 0.25, 0]);
  });
});

describe("laneProgress", () => {
  it("lets the first of a timed race move with the time", () => {
    const race = raceOn("many words", 0, undefined, {
      mode: { ...raceOn("x", 0).mode, completeOn: "timeEnd", amount: 30 },
    });
    const lanes = [lane("a", 100), lane("b", 50), lane("c", 0)];
    const at = (ms: number) => lanes.map((l) => laneProgress(l, race, lanes, ms));
    expect(at(15_000)).toEqual([0.5, 0.25, 0]);
    expect(at(40_000)).toEqual([1, 0.5, 0]);
    const none = [lane("a", 0)];
    expect(laneProgress(none[0], race, none, 5000)).toBe(0);
  });
});
