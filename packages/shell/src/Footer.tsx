import clsx from "clsx";

export interface FooterProps {
  immersive: boolean;
}

/** Empty for now; it keeps its height, so the main section stays centred. */
export function Footer({ immersive }: FooterProps) {
  return (
    <footer className={clsx("section", { "fade-out": immersive })} id="footer" />
  );
}
