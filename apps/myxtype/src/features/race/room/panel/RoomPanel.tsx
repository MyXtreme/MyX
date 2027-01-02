import type { MouseEvent } from "react";
import { Check, Copy, Flag, LogOut } from "lucide-react";
import { Select } from "@myx/ui";
import { MODIFIER_ICONS } from "../../../session/config/configIcons";
import { ConfigButton } from "../../../session/config/ConfigButton";
import { useRoomPanel } from "./useRoomPanel";
import styles from "./room-panel.module.css";

const ICON = { size: 16, "aria-hidden": true } as const;

// Focus stays off the buttons, or the first space of a race would press one.
const keepFocus = (event: MouseEvent) => event.preventDefault();

/**
 * Between races: the way in for friends, the next race, and the way out. Under
 * the results of the last race it is a single row.
 */
export function RoomPanel({ compact }: { compact: boolean }) {
  const panel = useRoomPanel();
  if (!panel) return null;
  const { invite, choices, label, waitingFor, start, next, onLeave } = panel;

  return (
    <div className={styles.panel} data-compact={compact || undefined}>
      {invite && (
        <div className={styles.invite}>
          <span className={styles.link}>{invite.link}</span>
          <button
            type="button"
            className={styles.quiet}
            onMouseDown={keepFocus}
            onClick={invite.onCopy}
          >
            {invite.copied ? <Check {...ICON} /> : <Copy {...ICON} />}
            {invite.copied ? "Copied" : "Copy the link"}
          </button>
        </div>
      )}

      <div className={styles.row}>
        {choices ? (
          <>
            <Select label="Race" {...choices.length} />
            {choices.modifiers.map(({ key, label, on, onToggle }) => {
              const Icon = MODIFIER_ICONS[key];
              return (
                <ConfigButton
                  key={key}
                  icon={<Icon {...ICON} />}
                  label={label}
                  on={on}
                  mark
                  pressed={on}
                  onClick={onToggle}
                />
              );
            })}
          </>
        ) : (
          label && <span className={styles.label}>{label}</span>
        )}
      </div>

      <div className={styles.row}>
        {waitingFor && (
          <span className={styles.waiting} role="status">
            {waitingFor}
          </span>
        )}
        {[start, next].map(
          (action) =>
            action && (
              <button
                key={action.label}
                type="button"
                className={styles.primary}
                onMouseDown={keepFocus}
                onClick={action.onClick}
              >
                <Flag {...ICON} />
                {action.label}
              </button>
            ),
        )}
        <button
          type="button"
          className={styles.quiet}
          onMouseDown={keepFocus}
          onClick={onLeave}
        >
          <LogOut {...ICON} />
          Leave
        </button>
      </div>
    </div>
  );
}
