import clsx from "clsx";
import { memo, type CSSProperties, type ReactNode } from "react";
import { ProgressNumber } from "../progress/ProgressNumber";
import { ProgressOutline } from "../progress/ProgressOutline";
import { ProgressTopBar } from "../progress/ProgressTopBar";
import { StartLineUnderline } from "./StartLineUnderline";
import { wordTokens, type LiveWord } from "./textTokens";
import type { TextViewModel } from "./useTextView";
import styles from "./typing-text.module.css";

interface TextViewProps {
  view: TextViewModel;
  /** Takes the place of the progress, e.g. a countdown. */
  notice?: ReactNode;
  /** Laid over the text and scrolled with it, e.g. more carets. */
  children?: ReactNode;
}

/** The text of a run with its caret and its progress. */
export function TextView({ view, notice, children }: TextViewProps) {
  const {
    text,
    words,
    setSpan,
    getSpan,
    caretRef,
    caretMotion,
    caretBlinks,
    textStyle,
    layoutKey,
    startLineCue,
    scrolledLines,
    progress,
    progressStyle,
    running,
    getElapsedMs,
    idle,
  } = view;

  return (
    <div className={styles.typingText} data-progress={progressStyle}>
      {notice ? (
        <div className={styles.testProgress}>{notice}</div>
      ) : (
        progressStyle === "number" && (
          <div className={clsx(styles.testProgress, !running && "fade-out")}>
            <ProgressNumber count={progress.count} />
          </div>
        )
      )}
      {progressStyle === "bar" && (
        <ProgressTopBar
          progress={progress}
          running={running}
          getElapsedMs={getElapsedMs}
        />
      )}
      <div className={styles.frame}>
        {progressStyle === "outline" && (
          <ProgressOutline
            progress={progress}
            running={running}
            getElapsedMs={getElapsedMs}
          />
        )}
        <div className={styles.typingArea} style={textStyle}>
          <div
            className={styles.typingContent}
            style={{ "--scrolled-lines": scrolledLines } as CSSProperties}
          >
            {words.map((word) => (
              <Word key={word.start} {...word} setSpan={setSpan} />
            ))}
            {/* Where the caret rests once the last character is typed. */}
            <span
              key={text.length}
              ref={(span) => setSpan(text.length, span)}
              className={styles.endAnchor}
            />
            {children}
            <span
              ref={caretRef}
              className={styles.caret}
              data-motion={caretMotion}
              data-blink={caretBlinks}
              aria-hidden="true"
            />
            {startLineCue && (
              <StartLineUnderline
                getSpan={getSpan}
                textKey={text}
                layoutKey={layoutKey}
                visible={idle}
              />
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

/** One word. A key changes one or two of them, and only those are drawn again. */
const Word = memo(function Word({
  setSpan,
  ...word
}: LiveWord & Pick<TextViewModel, "setSpan">) {
  return (
    <span>
      {wordTokens(word).map((token) =>
        token.kind === "text" ? (
          <span
            key={token.index}
            ref={(span) => setSpan(token.index, span)}
            className={styles[token.classNameKey]}
          >
            {token.char}
          </span>
        ) : (
          <span key={token.key} className={styles.extraChar}>
            {token.char}
          </span>
        ),
      )}
    </span>
  );
});
