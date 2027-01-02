import { useTypingEngine } from "../engine/useTypingEngine";
import { TextView } from "./TextView";
import { useTextView } from "./useTextView";

/** The text of a test of the user's own. */
export default function TypingText() {
  const view = useTextView(useTypingEngine());
  return <TextView view={view} />;
}
