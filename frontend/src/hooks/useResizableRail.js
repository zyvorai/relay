// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import { useCallback, useEffect, useRef, useState } from 'react';

export function useResizableRail({
  storageKey = 'relay-rail',
  defaultWidth = 212,
  min = 180,
  max = 320,
  collapsedWidth = 56,
  handleSide = 'right',
} = {}) {
  const [width, setWidth] = useState(defaultWidth);
  const [collapsed, setCollapsed] = useState(false);
  const [hydrated, setHydrated] = useState(false);
  const dragging = useRef(false);
  const lastClick = useRef(0);

  useEffect(() => {
    try {
      const storedWidth = localStorage.getItem(`${storageKey}-width`);
      const storedCollapsed = localStorage.getItem(`${storageKey}-collapsed`);
      if (storedWidth) setWidth(Math.min(max, Math.max(min, parseInt(storedWidth, 10))));
      if (storedCollapsed) setCollapsed(storedCollapsed === '1');
    } catch {
      // private mode
    }
    setHydrated(true);
  }, [storageKey, min, max]);

  useEffect(() => {
    if (!hydrated) return;
    try {
      localStorage.setItem(`${storageKey}-width`, String(width));
    } catch {
      // ignore
    }
  }, [hydrated, storageKey, width]);

  useEffect(() => {
    if (!hydrated) return;
    try {
      localStorage.setItem(`${storageKey}-collapsed`, collapsed ? '1' : '0');
    } catch {
      // ignore
    }
  }, [hydrated, storageKey, collapsed]);

  const toggleCollapsed = useCallback(() => {
    setCollapsed((v) => !v);
  }, []);

  const startDrag = useCallback(
    (e) => {
      if (collapsed || typeof document === 'undefined') return;
      e.preventDefault?.();
      dragging.current = true;
      const startX = e.clientX ?? e.nativeEvent?.clientX ?? 0;
      const startWidth = width;
      document.body.style.cursor = 'col-resize';
      document.body.style.userSelect = 'none';

      function onMove(ev) {
        const raw = handleSide === 'right' ? ev.clientX - startX : startX - ev.clientX;
        setWidth(Math.min(max, Math.max(min, startWidth + raw)));
      }
      function onUp() {
        dragging.current = false;
        document.body.style.cursor = '';
        document.body.style.userSelect = '';
        window.removeEventListener('mousemove', onMove);
        window.removeEventListener('mouseup', onUp);
      }
      window.addEventListener('mousemove', onMove);
      window.addEventListener('mouseup', onUp);
    },
    [collapsed, width, min, max, handleSide],
  );

  const onHandleMouseDown = useCallback(
    (e) => {
      const now = Date.now();
      if (now - lastClick.current < 350) {
        setCollapsed(true);
        lastClick.current = 0;
        return;
      }
      lastClick.current = now;
      startDrag(e);
    },
    [startDrag],
  );

  return {
    width,
    collapsed,
    setCollapsed,
    toggleCollapsed,
    effectiveWidth: collapsed ? collapsedWidth : width,
    startDrag,
    onHandleMouseDown,
  };
}
