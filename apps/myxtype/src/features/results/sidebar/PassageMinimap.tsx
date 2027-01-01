import { PASSAGE_ID, type PassageWord } from "../passageModel";
import { GUTTER, usePassageMinimap } from "./usePassageMinimap";
import styles from "./passage-minimap.module.css";

/**
 * An abstract, editor-style map of the passage and its scrollbar: one strip
 * per word, colored where mistakes landed, a lens over the rows on screen.
 */
export function PassageMinimap({ words }: { words: readonly PassageWord[] }) {
  const { ref, ...map } = usePassageMinimap(words);

  return (
    <div
      ref={ref}
      className={styles.minimap}
      tabIndex={0}
      role="scrollbar"
      aria-label="Passage map. Up and down arrows scroll the passage."
      aria-controls={PASSAGE_ID}
      aria-orientation="vertical"
      aria-valuenow={map.scrollPosition}
      aria-valuemin={0}
      aria-valuemax={map.scrollMax}
      {...map.handlers}
    >
      {map.ready && (
        <svg
          className={styles.svg}
          width={map.width}
          height={map.svgHeight}
          aria-hidden="true"
        >
          <g transform={`translate(${GUTTER} ${GUTTER})`}>
            {map.strips.map((strip) => (
              <rect
                key={strip.key}
                x={strip.x}
                y={strip.y}
                width={strip.width}
                height={strip.height}
                rx={Math.min(1, strip.height / 2)}
                style={{ fill: strip.colorVar }}
                opacity={strip.shownOpacity}
                className={styles.strip}
              />
            ))}
          </g>
        </svg>
      )}

      {map.ready && map.lens && (
        <div
          className={styles.lens}
          aria-hidden="true"
          style={{
            transform: `translateY(${map.lens.offset}px)`,
            height: map.lens.height,
          }}
        />
      )}
    </div>
  );
}
