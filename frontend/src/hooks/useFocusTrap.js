// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import { useEffect } from 'react';
import { getFocusable, trapTab } from '../utils/focus';

/**
 * While `active`, keeps Tab focus inside the element behind `ref`, moves focus
 * into it on open (first focusable, or `initialFocus()` when given), optionally
 * handles Escape, and restores focus to the previously focused element on close.
 * Web only; a no-op on native.
 */
export function useFocusTrap(ref, active, { onEscape, initialFocus } = {}) {
  useEffect(() => {
    if (!active || typeof document === 'undefined') return undefined;
    const previous = document.activeElement;
    const raf = requestAnimationFrame(() => {
      const node = ref.current;
      if (!node) return;
      const target = initialFocus?.(node) || getFocusable(node)[0];
      target?.focus?.();
    });
    function onKeyDown(e) {
      if (e.key === 'Escape' && onEscape) {
        e.preventDefault();
        onEscape();
        return;
      }
      trapTab(e, ref.current);
    }
    document.addEventListener('keydown', onKeyDown, true);
    return () => {
      cancelAnimationFrame(raf);
      document.removeEventListener('keydown', onKeyDown, true);
      if (previous && typeof previous.focus === 'function' && document.contains(previous)) previous.focus();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active]);
}
