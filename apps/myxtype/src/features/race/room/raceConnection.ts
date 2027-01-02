import { createKeyBatches } from "./keyBatches";
import type { RaceLane, RoomHears, RoomSays, RoomState } from "./protocol";
import { createServerClock } from "./serverClock";

/** Why a room can't be had, or no longer. */
export type RoomEnd =
  | "full"
  /** The same player came in from another tab. */
  | "replaced"
  /** A quick match that the server forgot, e.g. because it restarted. */
  | "gone"
  | "invalid-room"
  | "unreachable";

/** A way into the room, or why there is none. */
export type TicketAnswer =
  | { ticket: string; url: string }
  | { refused: "invalid-room" }
  | null;

export interface RaceConnectionOptions {
  /** For the first connection, and again when the room forgot this player. */
  getTicket: () => Promise<TicketAnswer>;
  /** Whether a room that is gone can be opened again: only one with a code. */
  reopens: boolean;
  onState: (state: RoomState) => void;
  onProgress: (lanes: RaceLane[]) => void;
  /** What to add to performance.now() for the server's time. */
  onClock: (aheadMs: number) => void;
  /** The connection broke; it is being set up again. */
  onLost: () => void;
  /** It is over for good. */
  onEnd: (reason: RoomEnd) => void;
}

export type RaceConnection = ReturnType<typeof openRaceConnection>;

/** Short enough for the others to see every key, long enough to be few. */
const BATCH_MS = 60;
/** A silent connection is noticed after two of these. */
const PING_MS = 2000;
/** At first a few in a row, to know the server's clock before a race starts. */
const FIRST_PINGS = 5;
const RETRY_DELAYS_MS = [0, 500, 1000, 2000, 3000, 5000];
const GIVE_UP_MS = 60_000;

/**
 * One player's connection to a race room. When it breaks it comes back by
 * itself, and then sends the keys that got lost. It knows nothing of the store:
 * whoever opens it hears about everything through the options.
 */
export function openRaceConnection(options: RaceConnectionOptions) {
  const keys = createKeyBatches();
  const clock = createServerClock();
  let socket: WebSocket | null = null;
  /** Brings this player back into the room. */
  let token: string | null = null;
  /** The room has answered on this connection, so keys can go out. */
  let inRoom = false;
  let over = false;
  let pinged = { count: 0, at: 0, answered: true };
  let failures = 0;
  let lostAt: number | null = null;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;

  const send = (message: RoomHears) => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify(message));
    }
  };

  const flush = () => {
    const batch = keys.cut();
    if (batch && inRoom) send({ type: "keys", batch });
  };
  const batchTimer = setInterval(flush, BATCH_MS);

  const ping = () => {
    pinged = { count: pinged.count + 1, at: performance.now(), answered: false };
    send({ type: "ping", at: pinged.at });
  };
  const pingTimer = setInterval(() => {
    if (!inRoom) return;
    if (pinged.answered) ping();
    else lose(); // nothing came back for a whole interval
  }, PING_MS);

  const close = () => {
    over = true;
    clearInterval(batchTimer);
    clearInterval(pingTimer);
    clearTimeout(retryTimer);
    const open = socket;
    socket = null;
    open?.close(1000);
  };
  const end = (reason: RoomEnd) => {
    close();
    options.onEnd(reason);
  };

  /** The connection is no good: forget it and try another. */
  const lose = () => {
    const broken = socket;
    socket = null;
    broken?.close();
    if (inRoom) options.onLost();
    inRoom = false;
    retry();
  };
  const retry = () => {
    lostAt ??= performance.now();
    if (performance.now() - lostAt > GIVE_UP_MS) return end("unreachable");
    const delay = RETRY_DELAYS_MS[Math.min(failures, RETRY_DELAYS_MS.length - 1)];
    failures += 1;
    clearTimeout(retryTimer);
    retryTimer = setTimeout(() => void connect(), delay);
  };

  const receive = (message: RoomSays) => {
    switch (message.type) {
      case "welcome":
        token = message.data.token;
        failures = 0;
        lostAt = null;
        pinged = { count: 0, at: 0, answered: true };
        ping();
        return;
      case "pong": {
        const { at, now } = message.data;
        pinged.answered = true;
        options.onClock(clock.add(at, performance.now(), now));
        if (pinged.count < FIRST_PINGS) ping();
        return;
      }
      case "state": {
        const back = !inRoom;
        inRoom = true;
        // First, as it may say that another race has begun meanwhile.
        options.onState(message.data);
        if (!back) return;
        // What didn't arrive goes out again, before anything newer.
        for (const batch of keys.after(message.data.seq)) {
          send({ type: "keys", batch });
        }
        return;
      }
      case "progress":
        options.onProgress(message.data.lanes);
        return;
      case "full":
      case "replaced":
        return end(message.type);
      case "refused":
        // The ticket got too old, or the server no longer knows this player.
        token = null;
        if (message.data.code === "room-gone" && !options.reopens) {
          return end("gone");
        }
        return lose();
    }
  };

  let url = "";
  const hello = async (): Promise<RoomHears | null> => {
    if (token !== null) return { type: "resume", token };
    const answer = await options.getTicket();
    if (answer && "refused" in answer) {
      if (!over) end(answer.refused);
      return null;
    }
    if (!answer) {
      if (!over) retry();
      return null;
    }
    url = answer.url;
    return { type: "enter", ticket: answer.ticket };
  };
  const connect = async () => {
    const greeting = await hello();
    if (greeting === null || over) return;
    const next = new WebSocket(url);
    socket = next;
    next.onopen = () => send(greeting);
    next.onmessage = ({ data }) => {
      if (next === socket) receive(JSON.parse(String(data)) as RoomSays);
    };
    next.onclose = () => {
      if (next === socket) lose();
    };
  };
  void connect();

  return {
    send,
    /** A new race: what was typed in the one before no longer matters. */
    beginRace: keys.reset,
    /** A key of this player, this long after the start of the race. */
    type: keys.add,
    /** Sends what is typed without waiting for more, as at the end of a run. */
    flush,
    close,
  };
}
