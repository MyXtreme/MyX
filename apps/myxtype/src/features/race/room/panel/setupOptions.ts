import type { SelectGroup } from "@myx/ui";
import type { TypingConfiguration } from "@myx/typing-core";
import { lengthLabel } from "../../../history/historyModel";
import type { CustomLengths } from "../../../session/preferences/typingPrefsSlice";
import { activityDefinition } from "../../../activities/activities";
import {
  lengthGroups,
  parseLengthChoice,
  type LengthChoice,
} from "../../../settings/typingSettingsOptions";
import type { QuoteLength, RoomSetup } from "../protocol";

/** What a race is typed on, as one choice: "words:50" or "quote:short". */
export type SetupChoice = LengthChoice | `quote:${QuoteLength}`;

/** The server's groups: up to 30 words, 60, 120, and more. */
const QUOTES: readonly { length: QuoteLength; label: string }[] = [
  { length: "short", label: "Short quote" },
  { length: "medium", label: "Medium quote" },
  { length: "long", label: "Long quote" },
  { length: "extra-long", label: "Extra long quote" },
];

export const setupChoice = ({ mode, quote }: RoomSetup): SetupChoice => {
  if (quote !== "") return `quote:${quote}`;
  return mode.completeOn === "timeEnd"
    ? `time:${mode.amount}`
    : `words:${mode.amount}`;
};

/** The usual lengths, the host's own, and quotes. */
export function setupGroups(
  { mode }: RoomSetup,
  own: TypingConfiguration,
  custom: CustomLengths,
): SelectGroup<SetupChoice>[] {
  const timed = mode.completeOn === "timeEnd";
  // The room's length is on the list too, whoever chose it.
  const inEffect: TypingConfiguration = {
    ...own,
    completeOn: mode.completeOn,
    duration: timed ? mode.amount : own.duration,
    wordRange: timed ? own.wordRange : mode.amount,
  };
  return [
    ...lengthGroups(activityDefinition("compete"), inEffect, custom),
    {
      label: "Quote",
      options: QUOTES.map(({ length, label }) => ({
        value: `quote:${length}` as const,
        label,
      })),
    },
  ];
}

/** The setup with another choice; the modifiers stay for random words. */
export function withChoice(setup: RoomSetup, choice: SetupChoice): RoomSetup {
  if (choice.startsWith("quote:")) {
    return { ...setup, quote: choice.slice("quote:".length) as QuoteLength };
  }
  const { unit, amount } = parseLengthChoice(choice as LengthChoice);
  return {
    mode: {
      ...setup.mode,
      completeOn: unit === "time" ? "timeEnd" : "textEnd",
      amount,
    },
    quote: "",
  };
}

/** For the players who can't choose: "50 words · numbers", "short quote". */
export const setupLabel = ({ mode, quote }: RoomSetup): string =>
  quote === ""
    ? lengthLabel(mode)
    : QUOTES.find(({ length }) => length === quote)!.label.toLowerCase();
