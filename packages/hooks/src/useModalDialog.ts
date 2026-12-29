import { useEffect, useRef, type MouseEvent, type SyntheticEvent } from "react";
import { useLatestRef } from "./useLatestRef";

/** The dialog's and its backdrop's own animations, not its content's. */
const animationsOf = (dialog: HTMLDialogElement) =>
  // Missing in jsdom, where nothing is animated.
  (dialog.getAnimations?.({ subtree: true }) ?? []).filter(
    ({ effect }) => (effect as KeyframeEffect | null)?.target === dialog,
  );

/**
 * Keeps a native <dialog> in step with `open` (showModal / close) and closes
 * it on a backdrop click. Spread the result on the <dialog>.
 *
 * On the way out the dialog first gets `data-closing`, and closes for real
 * when the animations that brings (@myx/ui styles/dialog-motion.css) are
 * done; `onClosed` runs then.
 */
export function useModalDialog(
  open: boolean,
  onClose: () => void,
  onClosed?: () => void,
) {
  const ref = useRef<HTMLDialogElement>(null);
  const latest = useLatestRef({ onClosed });

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open) {
      if (!dialog.open) dialog.showModal();
      return;
    }

    const close = () => {
      if (dialog.open) dialog.close();
      delete dialog.dataset.closing;
      latest.current.onClosed?.();
    };
    dialog.dataset.closing = "";
    const animations = dialog.open ? animationsOf(dialog) : [];
    // Reopened or gone before the animations end: this closing is off.
    let cancelled = false;
    if (animations.length === 0) close();
    else {
      void Promise.allSettled(animations.map(({ finished }) => finished)).then(
        () => {
          if (!cancelled) close();
        },
      );
    }
    return () => {
      cancelled = true;
      delete dialog.dataset.closing;
    };
  }, [open, latest]);

  return {
    ref,
    onClose,
    // Escape would close it on the spot; this way it fades like the rest.
    onCancel: (event: SyntheticEvent<HTMLDialogElement>) => {
      if (event.target !== event.currentTarget) return;
      event.preventDefault();
      onClose();
    },
    // A click on the backdrop lands on the dialog element itself.
    onClick: (event: MouseEvent<HTMLDialogElement>) => {
      if (event.target === event.currentTarget) onClose();
    },
  };
}
