// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import { useEffect } from 'react';

export function useKeyboardShortcut({ key, ctrlOrMeta = false, handler }) {
  useEffect(() => {
    if (typeof window === 'undefined') return undefined;
    function onKeyDown(e) {
      const mod = ctrlOrMeta ? e.metaKey || e.ctrlKey : true;
      if (!mod) return;
      if (e.key.toLowerCase() !== key.toLowerCase()) return;
      e.preventDefault();
      handler();
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [key, ctrlOrMeta, handler]);
}
