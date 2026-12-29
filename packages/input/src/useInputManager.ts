import { useWindowListener } from "@myx/hooks";
import { readKeyField } from "./KeyField";

/** A key press as the apps see it: the parts that matter, no DOM event. */
export interface InputKeyEvent {
  key: string;
  ctrlKey: boolean;
  altKey: boolean;
  metaKey: boolean;
  preventDefault: () => void;
}

export interface InputManagerOptions {
  onInputReceive: (event: InputKeyEvent) => void;
}

/**
 * Presses that never reach the app: bare modifiers, and an on-screen
 * keyboard's nameless ones, whose text arrives through the key field.
 */
const SILENT_KEYS = new Set([
  "Shift",
  "Control",
  "Alt",
  "Meta",
  "Unidentified",
  "Process",
]);

export function toInputKeyEvent(event: KeyboardEvent): InputKeyEvent | null {
  if (SILENT_KEYS.has(event.key)) return null;
  return {
    key: event.key,
    ctrlKey: event.ctrlKey,
    altKey: event.altKey,
    metaKey: event.metaKey,
    preventDefault: () => event.preventDefault(),
  };
}

const typedKey = (key: string): InputKeyEvent => ({
  key,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  preventDefault: () => {},
});

/**
 * Routes every window keydown (minus the silent ones) to one handler, and
 * what a KeyField receives without one. A keydown whose default is prevented
 * writes nothing to the field, so no key counts twice.
 */
export function useInputManager({ onInputReceive }: InputManagerOptions) {
  useWindowListener("keydown", (event) => {
    const input = toInputKeyEvent(event);
    if (input) onInputReceive(input);
  });
  useWindowListener("input", (event) => {
    for (const key of readKeyField(event.target)) onInputReceive(typedKey(key));
  });
}

export default useInputManager;
