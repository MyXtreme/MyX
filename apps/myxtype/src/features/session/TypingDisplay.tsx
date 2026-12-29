import ConfigBar from "./config/ConfigBar";
import styles from "./typing-display.module.css";
import TypingText from "./text/TypingText";

interface TypingDisplayProps {
  /** Changes with every reset: a new test starts with nothing typed. */
  attempt: number;
}

export default function TypingDisplay({ attempt }: TypingDisplayProps) {
  return (
    <div className={styles.typingDisplay}>
      <ConfigBar />
      <TypingText key={attempt} />
    </div>
  );
}
