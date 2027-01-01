import { Keyboard } from "lucide-react";
import { KeyField } from "@myx/input";
import { useTouchTyping } from "./useTouchTyping";
import styles from "./touch-typing.module.css";

interface TouchTypingProps {
  running: boolean;
  phone: boolean;
}

/**
 * Typing on a touch screen: a button that opens the on-screen keyboard. It
 * steps aside while the keyboard is open and is back when it closes. The
 * field lives outside the test, so a restart keeps the keyboard open.
 */
export function TouchTyping(props: TouchTypingProps) {
  const { fieldProps, showButton, onOpen } = useTouchTyping(props);
  return (
    <>
      <KeyField label="Type the test here" {...fieldProps} />
      {showButton && (
        <button type="button" className={styles.trigger} onClick={onOpen}>
          <Keyboard size={20} aria-hidden="true" />
          <span>
            Tap to type
            {props.phone && (
              <span className={styles.hint}>best with a real keyboard</span>
            )}
          </span>
        </button>
      )}
    </>
  );
}

/** Text only: nothing here can be pressed by accident. */
export function TouchTypingHint() {
  return (
    <p className={styles.suggestion}>
      No keyboard? Turn on the on-screen one in settings.
    </p>
  );
}
