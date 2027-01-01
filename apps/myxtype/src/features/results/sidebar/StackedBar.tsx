import clsx from "clsx";
import { cssVar } from "../presentation/cssVar";
import type { BarSegment } from "./stackedBarLayout";
import { useStackedBar } from "./useStackedBar";
import styles from "./stacked-bar.module.css";

export type { BarSegment } from "./stackedBarLayout";

interface StackedBarProps {
  /** Names the data shown, e.g. "Rhythm"; shown above the bar. */
  title: string;
  /** What it is for, until a segment is selected. */
  hint: string;
  /** Fixed slot count: segments keep their position so the bar can morph. */
  slots: number;
  segments: readonly BarSegment[];
  emptyLabel: string;
  /** Changes when the data changes subject: cross-fades the fills, clears the selection. */
  mode: string;
  /** The selected segment's key, or null when the selection is cleared. */
  onSelect: (key: string | null) => void;
}

/**
 * A 100% bar with its legend under it. A legend row selects its segment: the
 * rest dims, and the line under the title describes that segment. Select it
 * again, press Escape or click elsewhere to clear.
 */
export function StackedBar({
  title,
  hint,
  slots,
  segments,
  emptyLabel,
  mode,
  onSelect,
}: StackedBarProps) {
  const bar = useStackedBar({ slots, segments, mode, onSelect });

  return (
    <section {...bar.rootProps} className={styles.root} aria-label={title}>
      <header>
        <h3 className={styles.title}>{title}</h3>
        <p className={styles.hint} aria-live="polite">
          {bar.empty ? emptyLabel : (bar.selected?.detail ?? hint)}
        </p>
      </header>

      <div
        className={clsx(styles.track, bar.empty && styles.trackEmpty)}
        aria-hidden="true"
      >
        {bar.slots.map(({ index, segment, dimmed, grow, first }) => (
          <span
            key={index}
            className={clsx(styles.segment, dimmed && styles.dimmed)}
            style={{ flexGrow: grow }}
          >
            {segment && (
              <span
                key={mode}
                className={clsx(styles.fill, first && styles.fillFirst)}
                style={cssVar("--c", segment.colorVar)}
              />
            )}
          </span>
        ))}
      </div>

      {!bar.empty && (
        <div
          className={styles.rows}
          role="group"
          aria-label={`${title} segments`}
        >
          {bar.legend.map(({ segment, active, muted }) => (
            <button
              key={`${mode}-${segment.key}`}
              type="button"
              className={clsx(styles.row, {
                [styles.rowActive]: active,
                [styles.rowMuted]: muted,
              })}
              aria-pressed={active}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => bar.toggle(segment.key)}
            >
              <span
                className={styles.swatch}
                style={cssVar("--c", segment.colorVar)}
              />
              <span className={styles.label}>{segment.label}</span>
              <span className={styles.value}>{segment.value}</span>
            </button>
          ))}
        </div>
      )}
    </section>
  );
}
