import { useEffect, useRef, useState } from "react";

/** Less than this is the browser's own bars coming and going. */
const MIN_KEYBOARD_PX = 120;
/** With less than this left, the navigation gives its room to the app. */
const TIGHT_PX = 520;

/**
 * Opens the on-screen keyboard for a hidden field and keeps the app above
 * it. The keyboard covers the page instead of resizing it, so while it is
 * open the shell takes the height that is still visible (shell.css). It gives
 * up its footer, and its navigation too where little is left (phones).
 */
export function useSoftKeyboard() {
  const fieldRef = useRef<HTMLInputElement>(null);
  const [focused, setFocused] = useState(false);

  useEffect(() => {
    const viewport = window.visualViewport;
    if (!focused || !viewport) return;
    const root = document.documentElement;
    let width = root.clientWidth;
    let full = Math.max(root.clientHeight, viewport.height);
    let seen = false;

    const release = () => {
      delete root.dataset.keyboard;
      root.style.removeProperty("--visible-height");
    };
    const follow = () => {
      if (root.clientWidth !== width) {
        // Turned: the old height says nothing about the new one.
        width = root.clientWidth;
        full = root.clientHeight;
      }
      // Times the scale, so zooming in does not look like a keyboard.
      const visible = Math.round(viewport.height * viewport.scale);
      if (full - visible >= MIN_KEYBOARD_PX) {
        seen = true;
        root.dataset.keyboard = visible < TIGHT_PX ? "tight" : "open";
        root.style.setProperty("--visible-height", `${visible}px`);
        window.scrollTo(0, 0);
      } else if (seen) {
        // Closed with the phone's own button, which leaves the focus behind;
        // the next tap could not open it again.
        fieldRef.current?.blur();
      }
    };

    follow();
    viewport.addEventListener("resize", follow);
    return () => {
      viewport.removeEventListener("resize", follow);
      release();
    };
  }, [focused]);

  return {
    /** Keys go to the field; the keyboard is open, unless a real one is used. */
    focused,
    /** Call it straight from a tap. */
    open: () => fieldRef.current?.focus({ preventScroll: true }),
    fieldProps: {
      ref: fieldRef,
      onFocus: () => setFocused(true),
      onBlur: () => setFocused(false),
    },
  };
}
