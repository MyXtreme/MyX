import { describe, expect, it } from "vitest";
import { follow, type Motion } from "./progressMotion";

describe("following the typist", () => {
  const run = (from: Motion, target: number, fps: number, seconds: number) => {
    const path = [from];
    for (let i = 0; i < fps * seconds; i++) {
      path.push(follow(path[path.length - 1], target, 1 / fps));
    }
    return path;
  };

  it("eases to a new target without jumping or passing it", () => {
    const path = run({ value: 0, velocity: 0 }, 0.1, 60, 2).map((m) => m.value);
    const steps = path.slice(1).map((value, i) => value - path[i]);
    expect(Math.max(...steps)).toBeLessThan(0.1 * 0.06);
    expect(Math.min(...steps)).toBeGreaterThanOrEqual(0);
    expect(steps[0]).toBeLessThan(steps[5]); // it gathers speed
    expect(path.at(-1)).toBeCloseTo(0.1, 4);
  });

  it("moves the same whatever the frame rate", () => {
    const start = { value: 0, velocity: 0 };
    expect(run(start, 0.5, 30, 0.5).at(-1)!.value).toBeCloseTo(
      run(start, 0.5, 120, 0.5).at(-1)!.value,
      6,
    );
  });
});
