import { useEffect, useLayoutEffect } from "react";
import { useLatestRef, useReducedMotion } from "@myx/hooks";
import { clamp } from "@myx/utils";
import { follow, type Motion } from "./progressMotion";
import type { TestProgress } from "./useTestProgress";

export interface ProgressMotionOptions {
  progress: TestProgress;
  running: boolean;
  /** The run's own clock. */
  getElapsedMs: () => number;
}

const START: Motion = { value: 0, velocity: 0 };

/**
 * Calls `draw` with the fraction done, on every frame of a run. A timed test
 * reads the run's clock, so it moves evenly and ends with the test. A text
 * test follows the caret: faster as the user speeds up, slower as they slow
 * down. `draw` writes straight to the DOM; typing does not re-render for it.
 */
export function useProgressMotion(
  { progress, running, getElapsedMs }: ProgressMotionOptions,
  draw: (fraction: number) => void,
) {
  const reducedMotion = useReducedMotion();
  const latest = useLatestRef({ progress, getElapsedMs, draw });
  const moving = running && !reducedMotion;
  const { fraction } = progress;

  useEffect(() => {
    if (!moving) return;
    let motion = START;
    let before = performance.now();
    let frame = requestAnimationFrame(function next(now) {
      const { progress, getElapsedMs, draw } = latest.current;
      const seconds = Math.max(0, now - before) / 1000;
      before = now;
      if (progress.completeOn === "timeEnd") {
        const totalMs = progress.count.total * 1000 || 1;
        draw(clamp(getElapsedMs() / totalMs, 0, 1));
      } else {
        motion = follow(motion, progress.fraction, seconds);
        draw(motion.value);
      }
      frame = requestAnimationFrame(next);
    });
    return () => cancelAnimationFrame(frame);
  }, [moving, latest]);

  // At rest, or with reduced motion: where it stands, without moving there.
  useLayoutEffect(() => {
    if (!moving) latest.current.draw(fraction);
  }, [moving, fraction, latest]);
}
