// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

export const SUBNAV_ITEMS = [
  { id: 'dashboard', label: 'Overview' },
  { id: 'events', label: 'Events' },
  { id: 'dlq', label: 'DLQ' },
  { id: 'categories', label: 'Categories' },
  { id: 'policies', label: 'Policies' },
  { id: 'providers', label: 'Providers' },
  { id: 'simulator', label: 'Simulator' },
];

export const ADMIN_SUBNAV_ITEMS = [
  { id: 'settings', label: 'Settings' },
  { id: 'onboarding', label: 'Onboarding' },
];

export const CONTROL_LOOP_STAGES = [
  { id: 'accept', label: 'Accept', filter: 'all', icon: 'inbox' },
  { id: 'notify', label: 'Notify', filter: 'attention', icon: 'bell' },
  { id: 'ack', label: 'Ack', filter: 'awaiting_ack', icon: 'check-circle' },
  { id: 'act', label: 'Act', filter: 'critical', icon: 'zap' },
  { id: 'verify', label: 'Verify', filter: 'verified', icon: 'shield' },
];

export const ATTENTION_RAIL_ITEMS = [
  { id: 'attention', label: 'Attention queue', target: 'attention', icon: 'alert-triangle', countKey: 'total' },
  { id: 'dlq', label: 'DLQ', target: 'dlq', icon: 'archive', countKey: 'dlq' },
];

export function getSubnavItems(isAdmin) {
  return isAdmin ? [...SUBNAV_ITEMS, ...ADMIN_SUBNAV_ITEMS] : SUBNAV_ITEMS;
}

export function getCommandPaletteItems({ isAdmin, go, goEvents }) {
  const items = getSubnavItems(isAdmin).map((item) => ({
    id: item.id,
    label: item.label,
    group: 'Console',
    onSelect: () => go(item.id),
  }));
  items.push(
    { id: 'attention', label: 'Attention queue', group: 'Control loop', onSelect: () => goEvents('attention') },
    { id: 'failed', label: 'Failed events', group: 'Control loop', onSelect: () => goEvents('failed') },
  );
  return items;
}
