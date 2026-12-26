// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

/** Class that plays the spring page-in animation (see revatiConsoleCss). */
export const PAGE_IN_CLASS = 'revati-page-in';

export function prefersReducedMotion(win = typeof window !== 'undefined' ? window : undefined) {
  try {
    return Boolean(win && win.matchMedia && win.matchMedia('(prefers-reduced-motion: reduce)').matches);
  } catch {
    return false;
  }
}

/**
 * Restart a CSS animation on a DOM node (web only; no-op elsewhere).
 * Returns true when the animation was restarted.
 */
export function restartAnimation(node, className = PAGE_IN_CLASS, win) {
  if (!node || !node.classList || prefersReducedMotion(win)) return false;
  node.classList.remove(className);
  // Force reflow so the same class can replay.
  void node.offsetWidth;
  node.classList.add(className);
  return true;
}
