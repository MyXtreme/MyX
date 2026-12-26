import { AccountButton } from "./account/AccountButton";
import { AppWordmark } from "./AppWordmark";
import { SettingsButton } from "./settings/SettingsButton";

export interface NavigationProps {
  /** The app's part of the MyX name: "type" → MyXtype. */
  appName: string;
  immersive: boolean;
}

export function Navigation({ appName, immersive }: NavigationProps) {
  return (
    <nav className="section" id="navigation">
      <div className="container">
        <AppWordmark appName={appName} />
        <SettingsButton hidden={immersive} />
      </div>
      <AccountButton hidden={immersive} />
    </nav>
  );
}
