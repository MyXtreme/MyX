import {
  useMemo,
  useRef,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import { useElementSize } from "@myx/hooks";
import type { PassageWord } from "../passageModel";
import { useResultActions, useResultSync } from "../state/hooks";
import {
  buildMinimapModel,
  lastMapChar,
  minimapLens,
  scrollStepTarget,
  stripOpacity,
} from "./minimapModel";

/**
 * Gutter between the minimap's edge and its strips, so the viewport lens
 * (which sits slightly outside the strips) is never clipped by the
 * container's `overflow: hidden`.
 */
export const GUTTER = 5;
/** How far the lens reaches past the strips it covers, vertically. */
const LENS_BLEED = 3;

const directionOf = (key: string) =>
  key === "ArrowDown" ? 1 : key === "ArrowUp" ? -1 : null;

/** The minimap as the passage's scrollbar: drag, click, arrow keys. */
export function usePassageMinimap(words: readonly PassageWord[]) {
  const { ref, size } = useElementSize<HTMLDivElement>();
  const highlight = useResultSync((state) => state.highlight);
  const viewport = useResultSync((state) => state.viewport);
  const { scrollToChar } = useResultActions();
  const dragging = useRef(false);

  const model = useMemo(
    () =>
      buildMinimapModel(words, {
        width: Math.max(0, size.width - GUTTER * 2),
        height: Math.max(0, size.height - GUTTER * 2),
      }),
    [words, size],
  );
  const lens = minimapLens(model, viewport);

  const scrollToPointer = (event: PointerEvent<HTMLElement>) => {
    const box = event.currentTarget.getBoundingClientRect();
    const charIndex = model.charAt(
      event.clientX - box.left - GUTTER,
      event.clientY - box.top - GUTTER,
    );
    if (charIndex >= 0) scrollToChar(charIndex);
  };

  const endDrag = (event: PointerEvent<HTMLDivElement>) => {
    dragging.current = false;
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
  };

  const handlers = {
    onPointerMove: (event: PointerEvent<HTMLDivElement>) => {
      if (dragging.current) scrollToPointer(event);
    },
    onPointerDown: (event: PointerEvent<HTMLDivElement>) => {
      if (event.button !== 0) return;
      dragging.current = true;
      event.currentTarget.setPointerCapture(event.pointerId);
      scrollToPointer(event);
    },
    onPointerUp: endDrag,
    onPointerCancel: endDrag,
    onKeyDown: (event: KeyboardEvent<HTMLDivElement>) => {
      const direction = directionOf(event.key);
      if (model.rows.length === 0 || direction === null || !viewport) return;
      event.preventDefault();
      scrollToChar(scrollStepTarget(model, viewport, direction));
    },
  };

  return {
    ref,
    ready: size.width > 0,
    width: size.width,
    svgHeight: Math.max(size.height, model.contentHeight + GUTTER * 2),
    strips: model.strips.map((strip) => ({
      ...strip,
      shownOpacity: stripOpacity(strip, highlight),
    })),
    lens: lens && {
      offset: GUTTER + lens.top - LENS_BLEED,
      height: lens.bottom - lens.top + LENS_BLEED * 2,
    },
    scrollPosition: viewport?.firstChar ?? 0,
    scrollMax: lastMapChar(model),
    handlers,
  };
}
