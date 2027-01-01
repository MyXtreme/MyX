import type { MouseEvent } from "react";
import { useTransientFlag } from "@myx/hooks";
import { ArrowLeft, ArrowRight, RotateCcw, Send, Trophy } from "lucide-react";
import { IconButton } from "@myx/ui";
import { ScrollTextIcon } from "./ScrollTextIcon";
import styles from "./result-actions.module.css";

// Stroke comes from the global --icon-stroke token (see @myx/ui styles).
const ICON = { size: 20, "aria-hidden": true } as const;

const NOTICE_MS = 2200;

/** Where to go from a result; a button shows for each one given. */
export interface RunActions {
  onRetry?: () => void;
  onNext?: () => void;
  /** Leaves a past run. */
  onBack?: () => void;
  /** After a race. */
  onLeaderboard?: () => void;
}

interface ResultActionsProps extends RunActions {
  /** Omitted when there are no results to show (the error state). */
  onOpenMetrics?: () => void;
}

// Keeps focus where it was, so a click does not leave a stray focus ring.
const keepFocus = (event: MouseEvent) => event.preventDefault();

/**
 * What to do next, as icon buttons (the name is the label and the tooltip).
 * Centered under the card: session actions, then the ones about this result.
 */
export function ResultActions({
  onRetry,
  onNext,
  onBack,
  onLeaderboard,
  onOpenMetrics,
}: ResultActionsProps) {
  const [notice, onShare] = useTransientFlag(NOTICE_MS);

  return (
    <div className={styles.bar} role="group" aria-label="Next actions">
      <div className={styles.group}>
        {onBack && (
          <IconButton
            variant="bare"
            className={styles.action}
            data-primary
            label="Back to the test"
            title="back"
            onMouseDown={keepFocus}
            onClick={onBack}
          >
            <ArrowLeft {...ICON} />
          </IconButton>
        )}
        {onRetry && (
          <IconButton
            variant="bare"
            className={styles.action}
            label="Reset: same text again"
            title="reset"
            motion="spin-ccw"
            onMouseDown={keepFocus}
            onClick={onRetry}
          >
            <RotateCcw {...ICON} />
          </IconButton>
        )}
        {onNext && (
          <IconButton
            variant="bare"
            className={styles.action}
            data-primary
            label="Next test"
            title="next"
            motion="nudge-right"
            onMouseDown={keepFocus}
            onClick={onNext}
          >
            <ArrowRight {...ICON} />
          </IconButton>
        )}
        {onLeaderboard && (
          <IconButton
            variant="bare"
            className={styles.action}
            aria-haspopup="dialog"
            label="Leaderboard"
            title="leaderboard"
            motion="tilt"
            onMouseDown={keepFocus}
            onClick={onLeaderboard}
          >
            <Trophy {...ICON} />
          </IconButton>
        )}
      </div>

      {onOpenMetrics && (
        <div className={styles.group}>
          <IconButton
            variant="bare"
            className={styles.action}
            aria-haspopup="dialog"
            label="Metrics"
            title="metrics"
            motion="unroll"
            onClick={onOpenMetrics}
          >
            <ScrollTextIcon size={ICON.size} />
          </IconButton>
          <span className={styles.shareWrap}>
            <IconButton
              variant="bare"
              className={styles.action}
              label="Share result"
              title="share"
              motion="nudge-up-right"
              pressMotion="fly"
              onMouseDown={keepFocus}
              onClick={onShare}
            >
              <Send {...ICON} />
            </IconButton>
            <span className={styles.notice} data-show={notice} role="status">
              {notice ? "Shareable result card: coming soon" : ""}
            </span>
          </span>
        </div>
      )}
    </div>
  );
}
