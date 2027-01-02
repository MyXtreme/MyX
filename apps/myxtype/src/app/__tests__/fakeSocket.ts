import { vi } from "vitest";
import type {
  RaceOn,
  RoomHears,
  RoomSays,
  RoomState,
} from "../../features/race/room/protocol";

/** The server's end of a WebSocket. */
export class FakeSocket {
  static readonly OPEN = 1;
  /** Every connection of the test, the newest last. */
  static all: FakeSocket[] = [];
  /** Else the app gives a connection up after 2 seconds, as on a slow computer. */
  static answersPings = false;

  readyState = 0;
  readonly heard: RoomHears[] = [];
  closedWith: number | undefined;
  onopen?: () => void;
  onmessage?: (event: { data: string }) => void;
  onclose?: () => void;
  readonly url: string;

  constructor(url: string) {
    this.url = url;
    FakeSocket.all.push(this);
  }

  // --- What the app does.
  send(data: string) {
    const message = JSON.parse(data) as RoomHears;
    this.heard.push(message);
    if (message.type === "ping" && FakeSocket.answersPings) {
      this.says({ type: "pong", data: { at: message.at, now: Date.now() } });
    }
  }
  close(code?: number) {
    this.closedWith = code;
    this.readyState = 3;
  }

  // --- What the server does.
  open() {
    this.readyState = FakeSocket.OPEN;
    this.onopen?.();
  }
  says(message: RoomSays) {
    this.onmessage?.({ data: JSON.stringify(message) });
  }
  breaks() {
    this.readyState = 3;
    this.onclose?.();
  }
  /** Lets the player in. */
  welcomes(state: RoomState, token = "token") {
    this.open();
    this.says({ type: "welcome", data: { token } });
    this.says({ type: "state", data: state });
  }
  /** The messages of one kind, in order. */
  of<Kind extends RoomHears["type"]>(type: Kind) {
    return this.heard.filter((m) => m.type === type) as Extract<
      RoomHears,
      { type: Kind }
    >[];
  }
}

/** Replaces WebSocket, and returns the newest connection. */
export function stubSocket({ answersPings = false } = {}) {
  FakeSocket.all = [];
  FakeSocket.answersPings = answersPings;
  vi.stubGlobal("WebSocket", FakeSocket);
  return () => FakeSocket.all[FakeSocket.all.length - 1];
}

const MODE = {
  activity: "compete",
  completeOn: "textEnd",
  amount: 2,
  difficulty: { punctuation: false, numbers: false, uppercase: false },
} as const;

/** A private room with its host, "you", in it. */
export const roomState = (changes: Partial<RoomState> = {}): RoomState => ({
  you: "you",
  seq: 0,
  ticket: "",
  quick: false,
  host: "you",
  phase: "lobby",
  startsAt: null,
  setup: { mode: MODE, quote: "" },
  players: [{ id: "you", name: "Iks", away: false }],
  race: null,
  places: null,
  ...changes,
});

/** A race of everybody given, which starts in so many milliseconds. */
export const raceOn = (
  text: string,
  inMs: number,
  racers: { id: string; name: string; recorded?: boolean }[] = [
    { id: "you", name: "Iks" },
  ],
  changes: Partial<RaceOn> = {},
): RaceOn => ({
  mode: { ...MODE, amount: text.split(" ").length },
  text,
  source: null,
  startAt: new Date(Date.now() + inMs).toISOString(),
  racers: racers.map((racer) => ({ recorded: false, ...racer })),
  ...changes,
});
