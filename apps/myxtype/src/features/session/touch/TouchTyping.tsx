import { Keyboard } from "lucide-react";
import { KeyField } from "@myx/input";
import { useSoftKeyboard } from "@myx/shell";
import styles from "./touch-typing.module.css";

/**
 * Typing on a phone or tablet: a button that opens the on-screen keyboard.
 * It steps aside while the keyboard is open and is back when it closes. The
 * field lives outside the test, so a restart keeps the keyboard open.
 */
export function TouchTyping() {
  const { focused, open, fieldProps } = useSoftKeyboard();
  return (
    <>
      <KeyField label="Type the test here" {...fieldProps} />
      {!focused && (
        <button type="button" className={styles.trigger} onClick={open}>
          <Keyboard size={20} aria-hidden="true" />
          <span>
            Tap to type
            <span className={styles.hint}>best with a real keyboard</span>
          </span>
        </button>
      )}
    </>
  );
}
