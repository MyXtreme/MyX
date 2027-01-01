import type { SessionUpload } from "../../store/api";

/** A run the server has not confirmed yet, and whose it is. */
export interface PendingSession extends SessionUpload {
  userId: string;
}

/** One entry per run, so two tabs never overwrite each other's. */
const PREFIX = "myx:myxtype.pendingSession:";
/** A minute of typing is about 100 KB; localStorage holds about 5 MB. */
const MAX_SESSIONS = 20;

const keyOf = (id: string) => PREFIX + id;

function parse(raw: string | null): PendingSession | null {
  try {
    const saved = JSON.parse(raw ?? "null") as Partial<PendingSession> | null;
    return typeof saved?.userId === "string" &&
      typeof saved.session?.header?.id === "string"
      ? (saved as PendingSession)
      : null;
  } catch {
    return null;
  }
}

/** Every user's runs, oldest first. */
function loadAll(): PendingSession[] {
  const found: PendingSession[] = [];
  for (const key of Object.keys(localStorage)) {
    if (!key.startsWith(PREFIX)) continue;
    const pending = parse(localStorage.getItem(key));
    if (pending) found.push(pending);
    else localStorage.removeItem(key);
  }
  return found.sort(
    (a, b) => a.session.header.endTimestamp - b.session.header.endTimestamp,
  );
}

/**
 * The outbox: finished runs stay in localStorage until the server has
 * answered for them, so neither a lost connection nor a closed tab loses one.
 * When storage is full or blocked a run is only sent once, from memory.
 */
export const pendingSessions = {
  add(pending: PendingSession) {
    try {
      const saved = loadAll();
      for (const { session } of saved.slice(0, -(MAX_SESSIONS - 1))) {
        localStorage.removeItem(keyOf(session.header.id));
      }
      localStorage.setItem(
        keyOf(pending.session.header.id),
        JSON.stringify(pending),
      );
    } catch {
      // Not kept; see above.
    }
  },
  remove(id: string) {
    try {
      localStorage.removeItem(keyOf(id));
    } catch {
      // Blocked storage never held it.
    }
  },
  has(id: string): boolean {
    try {
      return localStorage.getItem(keyOf(id)) !== null;
    } catch {
      return false;
    }
  },
  /** This user's runs, oldest first. */
  of(userId: string): SessionUpload[] {
    try {
      return loadAll()
        .filter((pending) => pending.userId === userId)
        .map(({ session, ticket }) => ({ session, ticket }));
    } catch {
      return [];
    }
  },
};
