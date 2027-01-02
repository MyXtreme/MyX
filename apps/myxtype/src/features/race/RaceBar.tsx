import type { MouseEvent } from "react";
import { Trophy, Users, Zap, type LucideIcon } from "lucide-react";
import { useRaceBar } from "./useRaceBar";
import styles from "./race-bar.module.css";

// Focus stays off the buttons, or typing a space would press one.
const keepFocus = (event: MouseEvent) => event.preventDefault();

/** Under a race that hasn't started: whether it counts, and who else races. */
export function RaceBar() {
  const { text, fix, onLeaderboard, onQuickMatch, onFriends } = useRaceBar();
  return (
    <div className={styles.bar}>
      <span role="status">{text}</span>
      {fix && (
        <button
          type="button"
          className={styles.action}
          onMouseDown={keepFocus}
          onClick={fix.onClick}
        >
          {fix.label}
        </button>
      )}
      <Action icon={Trophy} label="Leaderboard" popup onClick={onLeaderboard} />
      <Action icon={Zap} label="Quick match" onClick={onQuickMatch} />
      <Action icon={Users} label="Race friends" onClick={onFriends} />
    </div>
  );
}

interface ActionProps {
  icon: LucideIcon;
  label: string;
  popup?: boolean;
  onClick: () => void;
}

/** An icon with its name, which a phone has no room for. */
function Action({ icon: Icon, label, popup, onClick }: ActionProps) {
  return (
    <button
      type="button"
      className={styles.action}
      aria-haspopup={popup ? "dialog" : undefined}
      aria-label={label}
      title={label}
      onMouseDown={keepFocus}
      onClick={onClick}
    >
      <Icon size={16} aria-hidden="true" />
      <span className={styles.label}>{label}</span>
    </button>
  );
}
