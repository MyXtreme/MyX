import { useLayoutEffect, useMemo, useRef } from "react";
import { useAppSelector } from "../../../../store/hooks";
import { selectRivalCarets } from "../../../session/preferences/typingPrefsSlice";
import { tonesOf } from "../lanes/laneModel";
import { selectRaceRoom } from "../roomSlice";

interface RivalCaretsOptions {
  getSpan: (index: number) => HTMLElement | null;
  /** Changes when the text is laid out anew. */
  layoutKey: string;
}

export interface RivalCaret {
  id: string;
  tone: number;
  position: number;
}

/**
 * The others' carets in the text, where the server says they are. The elements
 * are placed by hand, like the user's own caret: they move ten times a second.
 */
export function useRivalCarets({ getSpan, layoutKey }: RivalCaretsOptions) {
  const shown = useAppSelector(selectRivalCarets);
  const { room, lanes } = useAppSelector(selectRaceRoom);
  const elements = useRef(new Map<string, HTMLSpanElement>());

  const rivals = useMemo((): RivalCaret[] => {
    if (!shown || !room) return [];
    const tones = tonesOf(
      lanes.map(({ id }) => id),
      room.you,
    );
    return lanes
      .filter(
        ({ id, status, position }) =>
          // At the start everybody is in the same place.
          id !== room.you && status === "typing" && position > 0,
      )
      .map(({ id, position }) => ({ id, position, tone: tones.get(id) ?? 1 }));
  }, [shown, room, lanes]);

  useLayoutEffect(() => {
    for (const { id, position } of rivals) {
      const caret = elements.current.get(id);
      const anchor = getSpan(position);
      if (!caret) continue;
      // Ahead of the part of a timed text that is on screen so far.
      caret.hidden = anchor === null;
      if (anchor === null) continue;
      const y = anchor.offsetTop + (anchor.offsetHeight - caret.offsetHeight) / 2;
      // A new line is a jump: gliding there would cross the whole text.
      caret.dataset.animate = String(caret.style.top === `${y}px`);
      caret.style.top = `${y}px`;
      caret.style.transform = `translateX(${anchor.offsetLeft}px)`;
    }
  }, [rivals, getSpan, layoutKey]);

  return {
    rivals,
    setCaret: (id: string) => (element: HTMLSpanElement | null) => {
      if (element) elements.current.set(id, element);
      else elements.current.delete(id);
    },
  };
}
