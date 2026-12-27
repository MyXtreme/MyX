import clsx from "clsx";
import { UserRound } from "lucide-react";
import { IconButton } from "@myx/ui";
import { useAccountButton } from "./useAccountOverlay";

export interface AccountButtonProps {
  /** Faded out and inert to the pointer (focused layout). */
  hidden?: boolean;
}

/** The navigation's user icon; opens the shared account overlay. */
export function AccountButton({ hidden = false }: AccountButtonProps) {
  const { open, title, onOpen } = useAccountButton();
  return (
    <IconButton
      className={clsx({ "fade-out": hidden })}
      label="Account"
      title={title}
      motion="tilt"
      aria-haspopup="dialog"
      aria-expanded={open}
      onClick={onOpen}
    >
      <UserRound size={24} aria-hidden="true" />
    </IconButton>
  );
}
