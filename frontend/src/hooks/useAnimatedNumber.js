// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import { useEffect, useRef, useState } from 'react';
import { prefersReducedMotion } from '../theme';

export function useAnimatedNumber(target, durationMs = 650) {
  const [display, setDisplay] = useState(target);
  const fromRef = useRef(target);
  const displayRef = useRef(target);
  const rafRef = useRef(0);

  useEffect(() => {
    const reduced = prefersReducedMotion();
    if (reduced || !Number.isFinite(target)) {
      setDisplay(target);
      fromRef.current = target;
      displayRef.current = target;
      return undefined;
    }

    const from = fromRef.current;
    const start = performance.now();

    function tick(now) {
      const t = Math.min(1, (now - start) / durationMs);
      const eased = 1 - (1 - t) ** 3;
      const next = Math.round(from + (target - from) * eased);
      displayRef.current = next;
      setDisplay(next);
      if (t < 1) rafRef.current = requestAnimationFrame(tick);
      else fromRef.current = target;
    }

    cancelAnimationFrame(rafRef.current);
    rafRef.current = requestAnimationFrame(tick);
    return () => {
      cancelAnimationFrame(rafRef.current);
      fromRef.current = displayRef.current;
    };
  }, [target, durationMs]);

  return display;
}
