import { describe, expect, it } from "vitest";
import { fieldKeys } from "./fieldKeys";

describe("fieldKeys", () => {
  it("reads a typed character and a backspace", () => {
    expect(fieldKeys("--", "--a")).toEqual(["a"]);
    expect(fieldKeys("--ab", "--a")).toEqual(["Backspace"]);
    expect(fieldKeys("--a", "--a")).toEqual([]);
  });

  it("reads a word that arrives at once", () => {
    expect(fieldKeys("--", "--the ")).toEqual(["t", "h", "e", " "]);
  });

  it("retypes from the first character a correction changed", () => {
    expect(fieldKeys("--teh", "--the")).toEqual(["Backspace", "Backspace", "h", "e"]);
  });

  it("undoes the phone's typography", () => {
    expect(fieldKeys("--don", "--don\u2019")).toEqual(["'"]);
    expect(fieldKeys("--the ", "--the. ")).toEqual([" "]);
  });
});
