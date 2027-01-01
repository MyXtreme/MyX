import { useState } from "react";
import { useSoftKeyboard } from "@myx/shell";

interface TouchTypingOptions {
  running: boolean;
  phone: boolean;
}

/**
 * The on-screen keyboard's button: there before a run, gone while the
 * keyboard is open. In a run started on a real keyboard it stays away, so a
 * stray touch cannot open anything.
 */
export function useTouchTyping({ running, phone }: TouchTypingOptions) {
  const { focused, open, fieldProps } = useSoftKeyboard();
  const [used, setUsed] = useState(false);
  return {
    fieldProps,
    showButton: !focused && (!running || phone || used),
    onOpen: () => {
      setUsed(true);
      open();
    },
  };
}
