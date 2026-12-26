import clsx from "clsx";
import { UserRound } from "lucide-react";
import { IconButton } from "@myx/ui";
import { AppWordmark } from "./AppWordmark";
import { SettingsButton } from "./settings/SettingsButton";

export interface NavigationProps {
  /** The app's part of the MyX name: "type" → MyXtype. */
  appName: string;
  immersive: boolean;
  onOpenProfile?: () => void;
}

export function Navigation({
  appName,
  immersive,
  onOpenProfile,
}: NavigationProps) {
  return (
    <nav className="section" id="navigation">
      <div className="container">
        <AppWordmark appName={appName} />
        <SettingsButton hidden={immersive} />
      </div>
      <IconButton
        className={clsx({ "fade-out": immersive })}
        label="Profile"
        title="profile"
        motion="tilt"
        onClick={onOpenProfile}
      >
        <UserRound size={24} aria-hidden="true" />
      </IconButton>
    </nav>
  );
}
