import { X } from "lucide-react";
import { IconButton } from "../iconButton/IconButton";
import styles from "./close-button.module.css";

/** The X in the corner of an overlay. */
export function CloseButton({ onClick }: { onClick: () => void }) {
  return (
    <IconButton
      variant="bare"
      className={styles.close}
      label="Close"
      motion="grow"
      onClick={onClick}
    >
      <X size={20} aria-hidden="true" />
    </IconButton>
  );
}
