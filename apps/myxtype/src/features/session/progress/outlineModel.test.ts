import { describe, expect, it } from "vitest";
import {
  OUTLINE_STROKE,
  outlineBox,
  outlineOffset,
  outlineQuarters,
} from "./outlineModel";

describe("outline shape", () => {
  it("keeps the whole stroke inside its size", () => {
    const box = outlineBox({ width: 400, height: 200 });
    const half = OUTLINE_STROKE / 2;
    expect(box.x - half).toBe(0);
    expect(box.x + box.width + half).toBe(400);
    expect(box.y + box.height + half).toBe(200);
  });

  it("starts every quarter at the horizontal middle, top or bottom", () => {
    const starts = outlineQuarters(outlineBox({ width: 400, height: 200 })).map(
      (path) => path.split(" ").slice(1, 3).map(Number),
    );
    for (const [x] of starts) expect(Math.abs(x - 200)).toBeLessThan(1);
    expect(starts.map(([, y]) => y)).toEqual([1.5, 1.5, 198.5, 198.5]);
  });

  it("drains from full to nothing", () => {
    expect(outlineOffset(0)).toBeCloseTo(0);
    expect(outlineOffset(1)).toBe(-1);
  });
});
