import { expect, it } from "vitest";
import { sanitizeProgressStyle } from "./progressStyle";

it("keeps known styles, moves the earlier ones over, defaults the rest", () => {
  expect(sanitizeProgressStyle("outline")).toBe("outline");
  expect(sanitizeProgressStyle({ variant: "bar", direction: "grow" })).toBe("bar");
  expect(sanitizeProgressStyle({ variant: "bar", direction: "shrink" })).toBe(
    "outline",
  );
  expect(sanitizeProgressStyle({ variant: "number" })).toBe("number");
  for (const other of ["dial", null, undefined, 3]) {
    expect(sanitizeProgressStyle(other)).toBe("number");
  }
});
