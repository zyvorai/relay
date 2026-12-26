// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Focus helpers for modal surfaces (web only; every function is a safe no-op
// off-DOM so it can also be unit tested with plain objects).

export const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',');

/** Index to focus next when tabbing within `count` items, wrapping at both ends. */
export function nextFocusIndex(current, count, shift = false) {
  if (!count) return -1;
  if (current < 0 || current >= count) return shift ? count - 1 : 0;
  return (((current + (shift ? -1 : 1)) % count) + count) % count;
}

export function getFocusable(container) {
  if (!container || typeof container.querySelectorAll !== 'function') return [];
  return Array.from(container.querySelectorAll(FOCUSABLE_SELECTOR)).filter(
    (el) => !el.hasAttribute('hidden') && el.getAttribute('aria-hidden') !== 'true',
  );
}

/**
 * Keep Tab / Shift+Tab inside `container`. Returns true when the event was
 * handled (and default prevented).
 */
export function trapTab(event, container, doc = typeof document !== 'undefined' ? document : undefined) {
  if (!event || event.key !== 'Tab' || !container || !doc) return false;
  const items = getFocusable(container);
  if (!items.length) {
    event.preventDefault();
    return true;
  }
  const idx = items.indexOf(doc.activeElement);
  const next = nextFocusIndex(idx, items.length, !!event.shiftKey);
  // Only intercept at the edges (or when focus escaped); let the browser handle the middle.
  const atEdge = idx === -1 || (event.shiftKey ? idx === 0 : idx === items.length - 1);
  if (!atEdge) return false;
  event.preventDefault();
  items[next].focus();
  return true;
}
