import { useId, useState, type ReactNode } from "react";
import { useModalDialog } from "@myx/hooks";

interface SheetContent {
  title: string;
  badge?: ReactNode;
  children: ReactNode;
}

/**
 * The sheet's native dialog wiring, the id naming it, and what it shows.
 * While it closes that is what it showed last: its owner has often moved on
 * by then (signed in, back to another form). Once closed it holds nothing.
 */
export function useSheet(
  open: boolean,
  onClose: () => void,
  { title, badge, children }: SheetContent,
) {
  const [shown, setShown] = useState<SheetContent | null>(null);
  if (
    open &&
    (shown?.title !== title ||
      shown.badge !== badge ||
      shown.children !== children)
  ) {
    setShown({ title, badge, children });
  }
  const dialog = useModalDialog(open, onClose, () => setShown(null));
  const titleId = useId();
  return {
    dialog,
    titleId,
    title: shown?.title ?? title,
    badge: shown?.badge,
    content: shown?.children,
  };
}
