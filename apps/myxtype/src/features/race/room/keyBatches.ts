import type { KeyBatch } from "./protocol";

/**
 * A racer's keys on their way to the server, in numbered batches. All of a
 * race's are kept: after a dropped connection the server says which one came
 * last, and the rest is sent again.
 */
export function createKeyBatches() {
  let batches: KeyBatch[] = [];
  let loose: KeyBatch["keys"] = [];

  return {
    /** A new race: the numbers start over. */
    reset() {
      batches = [];
      loose = [];
    },
    add(key: string, at: number) {
      loose.push({ key, at });
    },
    /** Puts the keys since the last batch into one; null when there are none. */
    cut(): KeyBatch | null {
      if (loose.length === 0) return null;
      const batch = { seq: batches.length + 1, keys: loose };
      batches.push(batch);
      loose = [];
      return batch;
    },
    /** The batches the server doesn't have. */
    after: (seq: number): readonly KeyBatch[] => batches.slice(seq),
  };
}
