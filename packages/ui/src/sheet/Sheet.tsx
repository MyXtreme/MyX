import type { ReactNode } from "react";
import { CloseButton } from "../closeButton/CloseButton";
import { CustomScroller } from "../scroller/CustomScroller";
import { useSheet } from "./useSheet";
import styles from "./sheet.module.css";

export interface SheetProps {
  open: boolean;
  onClose: () => void;
  title: string;
  /** Beside the title, e.g. a status. */
  badge?: ReactNode;
  /** sm: a short list of values. md: forms and settings. */
  size?: "sm" | "md";
  children: ReactNode;
}

/**
 * A native modal dialog with a title, a close button and a custom-scrolled
 * body. Focus trap, Escape and the backdrop come with the <dialog>. The
 * content is mounted only while the sheet can be seen.
 */
export function Sheet({ open, onClose, size = "md", ...props }: SheetProps) {
  const { dialog, titleId, title, badge, content } = useSheet(open, onClose, props);

  return (
    <dialog {...dialog} className={styles.sheet} data-size={size} aria-labelledby={titleId}>
      <header className={styles.head}>
        <h2 id={titleId} className={styles.title}>
          {title}
        </h2>
        {badge && <span className={styles.badge}>{badge}</span>}
        <CloseButton onClick={onClose} />
      </header>
      <div className={styles.body}>
        <CustomScroller ariaLabel={title}>
          <div className={styles.content}>{content}</div>
        </CustomScroller>
      </div>
    </dialog>
  );
}
