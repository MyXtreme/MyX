import { useMemo, useRef } from "react";
import { useElementSize } from "@myx/hooks";
import { outlineBox, outlineOffset, outlineQuarters } from "./outlineModel";
import { useProgressMotion, type ProgressMotionOptions } from "./useProgressMotion";

/** The outline's shape, from the room it has, and its motion. */
export function useProgressOutline(options: ProgressMotionOptions) {
  const { ref, size } = useElementSize<HTMLDivElement>();
  const lineRef = useRef<SVGGElement>(null);
  useProgressMotion(options, (fraction) =>
    lineRef.current?.setAttribute(
      "stroke-dashoffset",
      String(outlineOffset(fraction)),
    ),
  );

  const shape = useMemo(() => {
    const box = outlineBox(size);
    return { box, quarters: outlineQuarters(box) };
  }, [size]);

  return { ref, lineRef, ready: size.width > 0 && size.height > 0, ...shape };
}
