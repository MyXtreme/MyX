import type { TypingRun } from "../../../store/api";
import { hasLeaderboard } from "../../activities/lengths";
import type {
  Submission,
  SubmissionStatus,
} from "../../submission/submission";

export interface TagText {
  label: string;
  /** What it means for the run, as the tooltip. */
  hint: string;
  tone: "quiet" | "good" | "bad";
}

const TAGS: Record<SubmissionStatus, TagText | null> = {
  local: null,
  submitting: {
    label: "saving",
    hint: "The server is checking this run.",
    tone: "quiet",
  },
  queued: {
    label: "waiting to upload",
    hint: "Kept on this device and sent when the server can be reached.",
    tone: "quiet",
  },
  outdated: {
    label: "reload to save",
    hint: "MyXtype was updated. This run is sent once you reload the page.",
    tone: "bad",
  },
  accepted: {
    label: "verified",
    hint: "The server replayed every key and saved this run.",
    tone: "good",
  },
  flagged: {
    label: "not ranked",
    hint: "Saved to your history, but it counts neither as a best nor for the leaderboard.",
    tone: "quiet",
  },
  rejected: {
    label: "not counted",
    hint: "The server couldn't verify this run, so it isn't in your history.",
    tone: "bad",
  },
};

const RANKED: TagText = {
  label: "ranked",
  hint: "The server replayed every key. Your best race shows on the leaderboard.",
  tone: "good",
};

/** Races of the usual lengths meet on a leaderboard, but not on a quote. */
const isRanked = ({ mode, source }: TypingRun) =>
  mode.activity === "compete" && hasLeaderboard(mode) && source === null;

/** What the result card says about a run's place in the history. */
export function tagText({ status, run }: Submission): TagText | null {
  const ranked = status === "accepted" && run !== null && isRanked(run);
  const tag = ranked ? RANKED : TAGS[status];
  return tag && run?.personalBest
    ? { ...tag, label: `${tag.label} \u00b7 personal best` }
    : tag;
}
