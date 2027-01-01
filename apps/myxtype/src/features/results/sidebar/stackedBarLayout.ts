/** One part of a 100% bar. */
export interface BarSegment {
  key: string;
  share: number; // 0..1
  colorVar: string;
  label: string;
  /** The number beside the label, e.g. "12" or "34%". */
  value: string;
  /** One line about it, shown while it is selected. */
  detail: string;
}

/** A fixed slot of the bar; empty slots keep their place so the bar morphs. */
export interface BarSlot {
  index: number;
  segment: BarSegment | null;
  dimmed: boolean;
  /** Flex weight; tiny shares still get a visible sliver. */
  grow: number;
  /** The first visible slot gets the rounded start. */
  first: boolean;
}

export interface LegendRow {
  segment: BarSegment;
  active: boolean;
  muted: boolean;
}

export interface StackedBarLayout {
  empty: boolean;
  slots: BarSlot[];
  legend: LegendRow[];
  selected: BarSegment | null;
}

const MIN_VISIBLE_SHARE = 0.035;

/** Where every segment sits, and how selection changes their look. */
export function layoutStackedBar(
  segments: readonly BarSegment[],
  slotCount: number,
  selectedKey: string | null,
): StackedBarLayout {
  const visibleAt = (i: number) => (segments[i]?.share ?? 0) > 0;
  const firstVisible = Array.from({ length: slotCount }, (_, i) => i).find(
    visibleAt,
  );

  const slots = Array.from({ length: slotCount }, (_, index): BarSlot => {
    const segment = visibleAt(index) ? segments[index] : null;
    return {
      index,
      segment,
      dimmed: selectedKey !== null && segment?.key !== selectedKey,
      grow: segment ? Math.max(segment.share, MIN_VISIBLE_SHARE) : 0,
      first: index === firstVisible,
    };
  });

  const legend = segments
    .filter((segment) => segment.share > 0)
    .map((segment) => ({
      segment,
      active: segment.key === selectedKey,
      muted: selectedKey !== null && segment.key !== selectedKey,
    }));

  return {
    empty: segments.every((segment) => segment.share <= 0),
    slots,
    legend,
    selected: legend.find((row) => row.active)?.segment ?? null,
  };
}
