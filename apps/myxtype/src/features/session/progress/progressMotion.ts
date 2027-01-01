import { clamp } from "@myx/utils";

/** How tightly the line follows the typist, per second: higher is tighter. */
const FOLLOW_RATE = 8;

export interface Motion {
  value: number;
  velocity: number;
}

/**
 * One frame of a critically damped spring towards the target: the speed
 * itself changes gradually, and it never swings past. Exact for any frame
 * length, so a slow screen sees the same motion.
 */
export function follow(
  { value, velocity }: Motion,
  target: number,
  seconds: number,
): Motion {
  const distance = value - target;
  const step = (velocity + FOLLOW_RATE * distance) * seconds;
  const decay = Math.exp(-FOLLOW_RATE * seconds);
  return {
    value: clamp(target + (distance + step) * decay, 0, 1),
    velocity: (velocity - FOLLOW_RATE * step) * decay,
  };
}
