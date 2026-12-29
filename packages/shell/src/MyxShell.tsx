import type { ReactNode } from "react";
import { AccountDialog } from "./account/AccountDialog";
import { Footer } from "./Footer";
import { Navigation } from "./Navigation";
import { SettingsDialog } from "./settings/SettingsDialog";
import { useShellChrome } from "./state/hooks";
import "./shell.css";

export interface MyxShellProps {
  /** The app's part of the MyX name: "type" → MyXtype. */
  appName: string;
  /**
   * The app's sections of the settings overlay (after the shared General
   * one). They should change only the app's own slices.
   */
  settings?: ReactNode;
  /** The app's sections of the account overlay, for a signed-in user. */
  account?: ReactNode;
  children: ReactNode;
}

/**
 * The frame every MyX app shares: navigation, the app's main, footer and
 * the settings and account overlays. In focused mode (from the store) the chrome fades.
 */
export function MyxShell({
  appName,
  settings,
  account,
  children,
}: MyxShellProps) {
  const { immersive } = useShellChrome();
  return (
    <div id="app">
      <Navigation appName={appName} immersive={immersive} />
      {children}
      <Footer immersive={immersive} />
      <SettingsDialog>{settings}</SettingsDialog>
      <AccountDialog>{account}</AccountDialog>
    </div>
  );
}
