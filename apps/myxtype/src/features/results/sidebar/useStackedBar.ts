import { useRef, useState, type KeyboardEvent } from "react";
import { useDismiss } from "@myx/hooks";
import { layoutStackedBar, type BarSegment } from "./stackedBarLayout";

interface StackedBarOptions {
  slots: number;
  segments: readonly BarSegment[];
  /** Changes when the data changes subject; clears the selection. */
  mode: string;
  onSelect: (key: string | null) => void;
}

/**
 * The bar's selection (scoped to the current mode) and every way to clear
 * it: select it again, Escape, or a click elsewhere.
 */
export function useStackedBar({ slots, segments, mode, onSelect }: StackedBarOptions) {
  const rootRef = useRef<HTMLElement>(null);
  const [selection, setSelection] = useState<{ mode: string; key: string } | null>(
    null,
  );
  const selectedKey = selection?.mode === mode ? selection.key : null;

  const select = (key: string | null) => {
    setSelection(key === null ? null : { mode, key });
    onSelect(key);
  };

  useDismiss(rootRef, selectedKey !== null, () => select(null));

  return {
    ...layoutStackedBar(segments, slots, selectedKey),
    toggle: (key: string) => select(key === selectedKey ? null : key),
    rootProps: {
      ref: rootRef,
      onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
        if (event.key === "Escape" && selectedKey !== null) {
          event.stopPropagation();
          select(null);
        }
      },
    },
  };
}
