import { useRef } from "react";
import { createPortal } from "react-dom";
import clsx from "clsx";
import { progressbarProps } from "./progressbarProps";
import { useProgressMotion, type ProgressMotionOptions } from "./useProgressMotion";
import styles from "./progress-top-bar.module.css";

/**
 * The progress along the very top of the screen. It lives in <body>, over the
 * page, so the shell's layout never knows about it.
 */
export function ProgressTopBar(props: ProgressMotionOptions) {
  const fillRef = useRef<HTMLDivElement>(null);
  useProgressMotion(props, (fraction) => {
    if (fillRef.current) fillRef.current.style.transform = `scaleX(${fraction})`;
  });

  return createPortal(
    <div
      className={clsx(styles.bar, !props.running && "fade-out")}
      {...progressbarProps(props)}
    >
      <div ref={fillRef} className={styles.fill} />
    </div>,
    document.body,
  );
}
