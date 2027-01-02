import { useEffect, useState } from "react";

const secondsUntil = (at: number) => Math.ceil((at - performance.now()) / 1000);

/**
 * Whole seconds until a moment (by performance.now()), counting down; null
 * without one. At and after the moment it is 0.
 */
export function useSecondsUntil(at: number | null): number | null {
  const [left, setLeft] = useState(() => (at === null ? null : secondsUntil(at)));
  const [target, setTarget] = useState(at);
  if (at !== target) {
    setTarget(at);
    setLeft(at === null ? null : secondsUntil(at));
  }

  useEffect(() => {
    if (at === null) return;
    let timer: ReturnType<typeof setTimeout>;
    const update = () => {
      const msLeft = at - performance.now();
      setLeft(Math.ceil(msLeft / 1000));
      // On to the next whole second.
      if (msLeft > 0) timer = setTimeout(update, (msLeft % 1000) + 1);
    };
    update();
    return () => clearTimeout(timer);
  }, [at]);

  return left === null ? null : Math.max(0, left);
}
