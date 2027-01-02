/** Enough to get past a slow answer, few enough to notice a clock that moved. */
const KEPT_ANSWERS = 8;

/**
 * Compares the server's clock with performance.now(). Each answer is right to
 * within half the time it took, so the quickest of the last ones is used.
 */
export function createServerClock() {
  let answers: { tookMs: number; aheadMs: number }[] = [];

  return {
    /**
     * Adds an answer and returns how many milliseconds to add to
     * performance.now() for the server's time.
     */
    add(askedAt: number, heardAt: number, serverNow: number): number {
      const tookMs = heardAt - askedAt;
      const aheadMs = serverNow - (askedAt + tookMs / 2);
      answers = [...answers, { tookMs, aheadMs }].slice(-KEPT_ANSWERS);
      return answers.reduce((best, next) => (next.tookMs < best.tookMs ? next : best))
        .aheadMs;
    },
  };
}

/** The same by this computer's own clock, which is usually about right. */
export const ownClock = () => Date.now() - performance.now();
