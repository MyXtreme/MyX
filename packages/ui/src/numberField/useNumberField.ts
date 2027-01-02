import { useState, type ChangeEvent, type KeyboardEvent } from "react";
import { clamp } from "@myx/utils";

export interface NumberFieldOptions {
  /** null while there is none. */
  value: number | null;
  min: number;
  max: number;
  onChange: (value: number | null) => void;
}

const textOf = (value: number | null) => (value === null ? "" : String(value));

/**
 * What is typed counts once the field is left or Enter is pressed: on the way
 * to 45 there is a 4, which may be too small. A number beyond a limit becomes
 * the limit. Escape brings back the last one.
 */
export function useNumberField({ value, min, max, onChange }: NumberFieldOptions) {
  const [draft, setDraft] = useState(textOf(value));
  const [known, setKnown] = useState(value);
  if (value !== known) {
    setKnown(value); // changed from outside
    setDraft(textOf(value));
  }

  const commit = () => {
    const next = draft === "" ? null : clamp(Number(draft), min, max);
    setDraft(textOf(next));
    if (next !== value) onChange(next);
  };

  return {
    value: draft,
    onChange: (event: ChangeEvent<HTMLInputElement>) =>
      setDraft(event.target.value.replace(/\D/g, "").slice(0, String(max).length)),
    onBlur: commit,
    onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
      if (event.key === "Enter") commit();
      if (event.key === "Escape") setDraft(textOf(value));
    },
  };
}
