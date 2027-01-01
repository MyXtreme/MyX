export const OUTLINE_STROKE = 3;
const OUTLINE_RADIUS = 16;
/** Neighbouring quarters overlap this much, so no seam shows between them. */
const SEAM = 0.5;

export interface OutlineBox {
  x: number;
  y: number;
  width: number;
  height: number;
  radius: number;
}

/** The outline's centre line: the whole stroke stays inside the given size. */
export function outlineBox(size: { width: number; height: number }): OutlineBox {
  const width = Math.max(0, size.width - OUTLINE_STROKE);
  const height = Math.max(0, size.height - OUTLINE_STROKE);
  return {
    x: OUTLINE_STROKE / 2,
    y: OUTLINE_STROKE / 2,
    width,
    height,
    radius: Math.min(OUTLINE_RADIUS, width / 2, height / 2),
  };
}

/**
 * The outline in four mirrored quarters, each from the middle of the top or
 * bottom side, around its corner, to the middle of the left or right side.
 */
export function outlineQuarters(box: OutlineBox): string[] {
  const { radius } = box;
  const middleX = box.x + box.width / 2;
  const middleY = box.y + box.height / 2;
  return [-1, 1].flatMap((down) =>
    [-1, 1].map((right) => {
      const edgeX = middleX + (right * box.width) / 2;
      const edgeY = middleY + (down * box.height) / 2;
      return [
        `M ${middleX - right * SEAM} ${edgeY}`,
        `H ${edgeX - right * radius}`,
        `A ${radius} ${radius} 0 0 ${right * down < 0 ? 1 : 0} ${edgeX} ${edgeY - down * radius}`,
        `V ${middleY - down * SEAM}`,
      ].join(" ");
    }),
  );
}

/**
 * The dash offset that leaves a fraction of every quarter drained (path length
 * 1, dash "1 1"): the gap opens at the horizontal middle and grows outward.
 */
export const outlineOffset = (fraction: number) => -fraction;
