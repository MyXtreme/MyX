import clsx from "clsx";
import type { CSSProperties } from "react";
import { ProgressNumber } from "../progress/ProgressNumber";
import { ProgressOutline } from "../progress/ProgressOutline";
import { ProgressTopBar } from "../progress/ProgressTopBar";
import { StartLineUnderline } from "./StartLineUnderline";
import { useTypingSurface } from "./useTypingSurface";
import styles from "./typing-text.module.css";

export default function TypingText() {
  const {
    text,
    tokens,
    setSpanRef,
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
  } = useTypingSurface();

  return (
    <div className={styles.typingText} data-progress={progressStyle}>
      {progressStyle === "number" && (
        <div className={clsx(styles.testProgress, !running && "fade-out")}>
          <ProgressNumber count={progress.count} />
        </div>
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
            {tokens.map((token) =>
              token.kind === "text" ? (
                <span
                  key={token.index}
                  ref={setSpanRef(token.index)}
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
            {/* Where the caret rests once the last character is typed. */}
            <span ref={setSpanRef(text.length)} className={styles.endAnchor} />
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
