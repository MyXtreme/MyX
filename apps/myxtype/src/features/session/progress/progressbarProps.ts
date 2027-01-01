import type { TestProgress } from "./useTestProgress";

/** What a drawn progress tells assistive technology. */
export const progressbarProps = ({
  progress,
  running,
}: {
  progress: TestProgress;
  running: boolean;
}) => ({
  role: "progressbar",
  "aria-label": "Test progress",
  "aria-hidden": !running,
  "aria-valuemin": 0,
  "aria-valuemax": 100,
  "aria-valuenow": Math.round(progress.fraction * 100),
});
