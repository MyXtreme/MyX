import type { TypingAnalysis } from "@myx/typing-core";
import type { Submission } from "../../submission/submission";
import { ResultActions, type RunActions } from "../actions/ResultActions";
import { MainCanvas } from "../canvas/MainCanvas";
import { HeroMetrics } from "../hero/HeroMetrics";
import { MetricsSheet } from "../metricsSheet/MetricsSheet";
import { Sidebar } from "../sidebar/Sidebar";
import { SidebarDock } from "../sidebar/SidebarDock";
import { RunTag } from "../tag/RunTag";
import { useResultCard } from "./useResultCard";
import styles from "./result-card.module.css";

interface ResultCardProps extends RunActions {
  results: TypingAnalysis;
  submission: Submission;
  /** Which run this is, when it is not the one just typed. */
  caption?: string;
}

/**
 * The post-test summary, read left to right by weight: the headline numbers,
 * the canvas that backs them up, then the optional sidebar. Next actions run
 * underneath, between how the run was stored and which run it is.
 */
export function ResultCard({
  results,
  submission,
  caption,
  ...actions
}: ResultCardProps) {
  const card = useResultCard(results, submission);
  const sidebar = (
    <Sidebar results={results} words={card.words} docked={card.docked} />
  );

  return (
    <section className={styles.card} aria-label="Test results">
      <div className={styles.hero}>
        <HeroMetrics summary={card.summary} />
      </div>
      <div className={styles.canvas}>
        <MainCanvas results={results} states={card.states} words={card.words} />
      </div>
      {card.docked ? (
        <SidebarDock>{sidebar}</SidebarDock>
      ) : (
        <div className={styles.sidebar}>{sidebar}</div>
      )}
      <div className={styles.actions}>
        <RunTag submission={submission} />
        <ResultActions {...actions} onOpenMetrics={card.openMetrics} />
        {caption && <span className={styles.caption}>{caption}</span>}
      </div>
      <MetricsSheet
        summary={card.summary}
        details={card.details}
        tag={<RunTag submission={submission} />}
        open={card.metricsOpen}
        onClose={card.closeMetrics}
      />
    </section>
  );
}
