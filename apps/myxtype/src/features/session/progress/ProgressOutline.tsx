import clsx from "clsx";
import { OUTLINE_STROKE } from "./outlineModel";
import { progressbarProps } from "./progressbarProps";
import type { ProgressMotionOptions } from "./useProgressMotion";
import { useProgressOutline } from "./useProgressOutline";
import styles from "./progress-outline.module.css";

/**
 * The progress as a line around the test text, over a faint full outline. It
 * drains from the middle of the top and bottom sides, mirrored both ways.
 */
export function ProgressOutline(props: ProgressMotionOptions) {
  const { ref, lineRef, ...outline } = useProgressOutline(props);
  const { box } = outline;

  return (
    <div
      ref={ref}
      className={clsx(styles.outline, !props.running && "fade-out")}
      {...progressbarProps(props)}
    >
      <svg className={styles.svg} strokeWidth={OUTLINE_STROKE} fill="none">
        {outline.ready && (
          <rect
            className={styles.track}
            x={box.x}
            y={box.y}
            width={box.width}
            height={box.height}
            rx={box.radius}
          />
        )}
        <g ref={lineRef} className={styles.line} strokeDasharray="1 1">
          {outline.ready &&
            outline.quarters.map((path) => (
              <path key={path} d={path} pathLength={1} />
            ))}
        </g>
      </svg>
    </div>
  );
}
