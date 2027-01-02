import { describe, expect, it } from "vitest";
import { roomInHash, roomLink } from "./roomLink";

describe("the link to a room", () => {
  it("leads there and back", () => {
    const here = new URL("https://myx.example/app/?x=1#race=OLD") as unknown as Location;
    const link = roomLink("K7M2QX", here);
    expect(link).toBe("https://myx.example/app/#race=K7M2QX");
    expect(roomInHash(new URL(link).hash)).toBe("K7M2QX");
  });

  it("is read in either case, and also when it is broken", () => {
    expect(roomInHash("#race=k7m2qx")).toBe("K7M2QX");
    expect(roomInHash("#race=K7M")).toBe("K7M"); // the server says it's no room
    for (const other of ["", "#", "#race=", "#race", "#verify-email=abc"]) {
      expect(roomInHash(other)).toBeNull();
    }
  });
});
