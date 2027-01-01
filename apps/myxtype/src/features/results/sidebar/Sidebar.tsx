import type { TypingAnalysis } from "@myx/typing-core";
import type { PassageWord } from "../passageModel";
import { PassageMinimap } from "./PassageMinimap";
import { StackedBar } from "./StackedBar";
import { useSidebar } from "./useSidebar";
import styles from "./sidebar.module.css";

const SLOTS = 7;

interface SidebarProps {
  results: TypingAnalysis;
  words: readonly PassageWord[];
}

/**
 * What the canvas is made of: rhythm with the graph, mistakes with the
 * passage. A passage too long for the canvas gets its map underneath.
 */
export function Sidebar({ results, words }: SidebarProps) {
  const { bar, showMap } = useSidebar(results, words);

  return (
    <aside className={styles.sidebar} aria-label="Breakdown">
      <StackedBar slots={SLOTS} {...bar} />
      {showMap && (
        <section className={styles.map} aria-label="Passage map">
          <header className={styles.mapHead}>
            <h3 className={styles.mapTitle}>Passage map</h3>
            <span className={styles.mapHint}>drag to scroll</span>
          </header>
          <PassageMinimap words={words} />
        </section>
      )}
    </aside>
  );
}
