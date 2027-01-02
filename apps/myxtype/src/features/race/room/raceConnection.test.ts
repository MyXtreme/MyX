import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { FakeSocket, roomState, stubSocket } from "../../../app/__tests__/fakeSocket";
import { openRaceConnection, type TicketAnswer } from "./raceConnection";

let newest: () => FakeSocket;

beforeEach(() => {
  vi.useFakeTimers();
  newest = stubSocket();
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function connect({
  reopens = true,
  tickets = [] as TicketAnswer[],
}: { reopens?: boolean; tickets?: TicketAnswer[] } = {}) {
  let issued = 0;
  const heard = {
    onState: vi.fn(),
    onProgress: vi.fn(),
    onClock: vi.fn(),
    onLost: vi.fn(),
    onEnd: vi.fn(),
  };
  const getTicket = vi.fn(async () => {
    issued += 1;
    const next = tickets.shift();
    return next === undefined ? { ticket: `ticket-${issued}`, url: "ws://race" } : next;
  });
  const connection = openRaceConnection({ getTicket, reopens, ...heard });
  return { connection, getTicket, ...heard };
}
/** Lets promises settle, and the time pass. */
const wait = (ms = 0) => vi.advanceTimersByTimeAsync(ms);

describe("a connection to a race room", () => {
  it("enters with a ticket and passes on what the room says", async () => {
    const { onState, onProgress } = connect();
    await wait();
    newest().welcomes(roomState());
    expect(newest().url).toBe("ws://race");
    expect(newest().heard[0]).toEqual({ type: "enter", ticket: "ticket-1" });
    expect(onState).toHaveBeenCalledWith(roomState());

    const lanes = [{ id: "you", status: "typing" as const, position: 3, wpm: 36 }];
    newest().says({ type: "progress", data: { lanes } });
    expect(onProgress).toHaveBeenCalledWith(lanes);
  });

  it("compares the clocks a few times at once, then now and then", async () => {
    const { onClock } = connect();
    await wait();
    newest().welcomes(roomState());
    // The server is 5000 ahead, and each way takes 20 ms, once 200.
    for (const way of [20, 200, 20, 20, 20]) {
      const { at } = newest().of("ping").at(-1)!;
      await wait(way);
      const now = performance.now() + 5000;
      await wait(way);
      newest().says({ type: "pong", data: { at, now } });
    }
    expect(onClock).toHaveBeenCalledTimes(5);
    for (const [ahead] of onClock.mock.calls) expect(ahead).toBeCloseTo(5000);
    expect(newest().of("ping")).toHaveLength(5);
    await wait(2000);
    expect(newest().of("ping")).toHaveLength(6);
  });

  it("sends keys in numbered batches, and the last ones at once", async () => {
    const { connection } = connect();
    await wait();
    newest().welcomes(roomState());
    connection.type("a", 100);
    connection.type("b", 120);
    expect(newest().of("keys")).toEqual([]);
    await wait(60);
    connection.type("c", 200);
    connection.flush();
    expect(newest().of("keys").map((m) => m.batch)).toEqual([
      { seq: 1, keys: [{ key: "a", at: 100 }, { key: "b", at: 120 }] },
      { seq: 2, keys: [{ key: "c", at: 200 }] },
    ]);

    connection.beginRace();
    connection.type("d", 90);
    connection.flush();
    expect(newest().of("keys").at(-1)?.batch.seq).toBe(1);
  });

  it("comes back after a break and sends what the server doesn't have", async () => {
    const { connection, onLost, getTicket } = connect();
    await wait();
    const first = newest();
    first.welcomes(roomState());
    for (const [i, key] of ["a", "b", "c"].entries()) {
      connection.type(key, i * 100);
      connection.flush();
    }
    first.breaks();
    expect(onLost).toHaveBeenCalledTimes(1);
    connection.type("d", 300); // typed on without a connection
    await wait(60);

    const second = newest();
    expect(second).not.toBe(first);
    second.welcomes(roomState({ seq: 1 })); // b and c never arrived
    expect(second.heard[0]).toEqual({ type: "resume", token: "token" });
    expect(second.of("keys").map((m) => [m.batch.seq, m.batch.keys[0].key])).toEqual([
      [2, "b"],
      [3, "c"],
      [4, "d"],
    ]);
    expect(getTicket).toHaveBeenCalledTimes(1);
  });

  it("sends nothing of a race that is over when it comes back", async () => {
    const { connection, onState } = connect();
    await wait();
    newest().welcomes(roomState());
    connection.type("a", 0);
    connection.flush();
    newest().breaks();
    await wait();
    // The room tells of another race first, so the numbers start over.
    onState.mockImplementation(() => connection.beginRace());
    expect(FakeSocket.all).toHaveLength(2);
    newest().welcomes(roomState({ seq: 0 }));
    expect(newest().of("keys")).toEqual([]);
  });

  it("notices a connection that has gone silent", async () => {
    const { onLost } = connect();
    await wait();
    const silent = newest();
    silent.welcomes(roomState());
    await wait(2000); // the first ping was never answered
    expect(onLost).toHaveBeenCalledTimes(1);
    await wait(1);
    expect(newest() === silent).toBe(false);
    silent.says({ type: "state", data: roomState({ host: "ghost" }) });
    silent.breaks(); // neither counts any more
    expect(onLost).toHaveBeenCalledTimes(1);
  });

  it("opens a room again that the server forgot, but not a quick match", async () => {
    const friends = connect();
    await wait();
    newest().welcomes(roomState());
    newest().breaks();
    await wait();
    newest().open();
    newest().says({ type: "refused", data: { code: "room-gone" } });
    await wait(1000);
    newest().open();
    expect(newest().heard[0]).toEqual({ type: "enter", ticket: "ticket-2" });
    expect(friends.onEnd).not.toHaveBeenCalled();

    const quick = connect({ reopens: false });
    await wait();
    newest().welcomes(roomState({ quick: true }));
    newest().breaks();
    await wait();
    newest().open();
    newest().says({ type: "refused", data: { code: "room-gone" } });
    expect(quick.onEnd).toHaveBeenCalledWith("gone");
  });

  it.each(["full", "replaced"] as const)("stays away after %s", async (type) => {
    const { onEnd } = connect();
    await wait();
    newest().welcomes(roomState());
    newest().says({ type, data: {} });
    newest().breaks();
    await wait(30_000);
    expect(onEnd).toHaveBeenCalledExactlyOnceWith(type);
    expect(FakeSocket.all).toHaveLength(1);
  });

  it("asks again for a ticket, until it is refused or a minute has passed", async () => {
    const slow = connect({ tickets: [null, null] });
    await wait(2000);
    expect(slow.getTicket).toHaveBeenCalledTimes(3);
    newest().welcomes(roomState());
    expect(slow.onState).toHaveBeenCalled();

    const wrong = connect({ tickets: [{ refused: "invalid-room" }] });
    await wait();
    expect(wrong.onEnd).toHaveBeenCalledExactlyOnceWith("invalid-room");

    const away = connect({ tickets: Array<null>(100).fill(null) });
    await wait(59_000);
    expect(away.onEnd).not.toHaveBeenCalled();
    await wait(10_000);
    expect(away.onEnd).toHaveBeenCalledExactlyOnceWith("unreachable");
  });

  it("says goodbye when it is closed, and does nothing after", async () => {
    const { connection, onEnd, onLost } = connect();
    await wait();
    newest().welcomes(roomState());
    connection.close();
    expect(newest().closedWith).toBe(1000);
    newest().breaks();
    connection.type("a", 1);
    await wait(30_000);
    expect(FakeSocket.all).toHaveLength(1);
    expect(newest().of("keys")).toEqual([]);
    expect(onEnd).not.toHaveBeenCalled();
    expect(onLost).not.toHaveBeenCalled();
  });
});
