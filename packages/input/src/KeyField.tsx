import type { CSSProperties, Ref } from "react";
import { FIELD_SEED, fieldKeys } from "./fieldKeys";

const ATTRIBUTE = "data-key-field";

/** The text each field held when it was last read. */
const lastRead = new WeakMap<HTMLInputElement, string>();

/** The keys typed into a key field since the last read; none for any other. */
export function readKeyField(target: EventTarget | null): string[] {
  if (!(target instanceof HTMLInputElement)) return [];
  if (!target.hasAttribute(ATTRIBUTE)) return [];
  const { value } = target;
  const keys = fieldKeys(lastRead.get(target) ?? FIELD_SEED, value);
  lastRead.set(target, value);
  return keys;
}

function reset(field: HTMLInputElement) {
  field.value = FIELD_SEED;
  lastRead.delete(field);
}

// Fixed to the top, or iOS scrolls the page to bring the field into view.
// Below 16px iOS would zoom in on it.
const HIDDEN: CSSProperties = {
  position: "fixed",
  top: 0,
  left: 0,
  width: 1,
  height: 1,
  padding: 0,
  border: 0,
  opacity: 0,
  fontSize: 16,
  pointerEvents: "none",
};

export interface KeyFieldProps {
  ref?: Ref<HTMLInputElement>;
  label: string;
  onFocus?: () => void;
  onBlur?: () => void;
}

/**
 * An unseen text field: focusing it opens the on-screen keyboard, and
 * useInputManager turns what is typed into keys. Focus it from a tap;
 * browsers open the keyboard for nothing else.
 */
export function KeyField({ ref, label, onFocus, onBlur }: KeyFieldProps) {
  return (
    <input
      ref={ref}
      {...{ [ATTRIBUTE]: "" }}
      type="text"
      style={HIDDEN}
      defaultValue={FIELD_SEED}
      aria-label={label}
      tabIndex={-1}
      autoComplete="off"
      autoCorrect="off"
      autoCapitalize="none"
      spellCheck={false}
      onFocus={(event) => {
        const field = event.currentTarget;
        reset(field);
        field.setSelectionRange(FIELD_SEED.length, FIELD_SEED.length);
        onFocus?.();
      }}
      onBlur={onBlur}
    />
  );
}
