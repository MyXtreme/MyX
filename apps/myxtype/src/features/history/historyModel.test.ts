import { describe, expect, it } from "vitest";
import { placingLabel, runLabel } from "./historyModel";

const mode = {
  activity: "compete",
  completeOn: "textEnd",
  amount: 50,
  difficulty: { punctuation: false, numbers: true, uppercase: false },
} as const;

describe("runLabel", () => {
  it("names the activity, the length and the modifiers", () => {
    expect(runLabel({ mode, race: null, source: null })).toBe("race · 50 words · numbers");
    const own = { ...mode, activity: "measure", completeOn: "timeEnd", amount: 45 } as const;
    expect(runLabel({ mode: own, race: null, source: null })).toBe("45 s · numbers");
  });

  it("says how a live race ended, and on which quote it was", () => {
    const source = { title: "Walden", author: "Henry David Thoreau" };
    expect(runLabel({ mode, race: { place: 2, players: 4 }, source })).toBe(
      "race · 2nd of 4 · Walden",
    );
    // Alone there is nobody to beat.
    expect(runLabel({ mode, race: { place: 1, players: 1 }, source })).toBe("race · Walden");
  });
});

describe("placingLabel", () => {
  it("counts in English", () => {
    const places = [1, 2, 3, 4, 5].map((place) => placingLabel({ place, players: 5 }));
    expect(places).toEqual(["1st of 5", "2nd of 5", "3rd of 5", "4th of 5", "5th of 5"]);
  });
});
