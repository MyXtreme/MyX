import clsx from "clsx";
import { PrivacyLink } from "./PrivacyLink";

export interface FooterProps {
  immersive: boolean;
}

/** As tall as it needs to be for the main section to stay centred. */
export function Footer({ immersive }: FooterProps) {
  return (
    <footer className={clsx("section", { "fade-out": immersive })} id="footer">
      <PrivacyLink />
    </footer>
  );
}
