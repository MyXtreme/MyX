import { useCallback, useLayoutEffect, useRef, useState } from "react";

/**
 * Keeps the caret's line at a fixed row: the text scrolls by whole lines as
 * the caret moves between them, or as a resize rewraps them. Returned as a
 * count of lines, so CSS keeps it right when the line height changes.
 * `caretIndex` is the text index the caret sits before; spans are registered
 * by text index (the end of the text has its own empty span). Extras can
 * wrap a word onto the next line, so their count is watched too.
 */
export function useAutoScroll(caretIndex: number, caretExtras = 0) {
  const [caretLine, setCaretLine] = useState(0);

  const spanRefsMap = useRef<Map<number, HTMLSpanElement | null>>(new Map());
  const measureRef = useRef<() => void>(() => {});

  /** Registers the span at a text index, or takes it away. */
  const setSpan = useCallback((index: number, elem: HTMLSpanElement | null) => {
    if (elem) spanRefsMap.current.set(index, elem);
    else spanRefsMap.current.delete(index);
  }, []);

  const getSpan = useCallback(
    (index: number) => spanRefsMap.current.get(index) ?? null,
    [],
  );

  useLayoutEffect(() => {
    measureRef.current = () => {
      const first = getSpan(0);
      const current = getSpan(caretIndex);
      if (!first || !current) return;
      const lineHeight = parseFloat(getComputedStyle(current).lineHeight);
      const line = Math.round(
        (current.offsetTop - first.offsetTop) / lineHeight,
      );
      // Measured after layout: this effect syncs state with the DOM. React
      // skips the render when the line did not change. NaN without a layout.
      setCaretLine(Math.max(0, line || 0));
    };
    measureRef.current();
  }, [caretIndex, caretExtras, getSpan]);

  useLayoutEffect(() => {
    const content = getSpan(0)?.offsetParent;
    if (!content || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => measureRef.current());
    observer.observe(content);
    return () => observer.disconnect();
  }, [getSpan]);

  return {
    scrolledLines: caretIndex === 0 ? 0 : caretLine,
    setSpan,
    getSpan,
  };
}
