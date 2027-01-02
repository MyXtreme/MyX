import type { CSSProperties } from "react";
import { Crown, History, WifiOff } from "lucide-react";
import type { LaneRow } from "./laneModel";
import { useRaceLanes } from "./useRaceLanes";
import styles from "./race-lanes.module.css";

const ICON = { size: 14, role: "img" } as const;

/**
 * Everybody in the room, a line each: in the lobby who is there, during a race
 * how far they are, and after it how they did.
 */
export function RaceLanes() {
  const { rows } = useRaceLanes();
  return (
    <ol className={styles.lanes} aria-label="Players">
      {rows.map((row) => (
        <Lane key={row.id} row={row} />
      ))}
    </ol>
  );
}

function Lane({ row }: { row: LaneRow }) {
  return (
    <li
      className={styles.lane}
      data-tone={row.tone}
      data-status={row.status}
      data-away={row.away || row.gone || undefined}
      style={{ "--progress": row.progress } as CSSProperties}
    >
      <span className={styles.place}>
        {row.place ?? <span className={styles.dot} aria-hidden="true" />}
      </span>
      <span className={styles.name} title={row.name}>
        <span className={styles.nameText}>{row.name}</span>
        {row.you && <span className={styles.you}>you</span>}
        {row.host && <Crown {...ICON} aria-label="host" />}
        {row.recorded && <History {...ICON} aria-label="an earlier run" />}
        {row.away && <WifiOff {...ICON} aria-label="connection lost" />}
      </span>
      <span className={styles.track} aria-hidden="true">
        <span className={styles.fill} />
      </span>
      <span className={styles.wpm}>
        {row.status === "out" ? (
          <span className={styles.out}>out</span>
        ) : (
          row.wpm !== null && (
            <>
              {row.wpm} <span className={styles.unit}>wpm</span>
            </>
          )
        )}
      </span>
      <span className={styles.accuracy}>{row.accuracy}</span>
    </li>
  );
}
