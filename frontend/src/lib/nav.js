// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

export const SUBNAV_ITEMS = [
  { id: 'dashboard', label: 'Overview' },
  { id: 'events', label: 'Events' },
  { id: 'dlq', label: 'DLQ' },
  { id: 'actions', label: 'Actions' },
  { id: 'categories', label: 'Categories' },
  { id: 'policies', label: 'Policies' },
  { id: 'oncall', label: 'On-call' },
  { id: 'silences', label: 'Silences' },
  { id: 'providers', label: 'Providers' },
  { id: 'simulator', label: 'Simulator' },
];

export const ADMIN_SUBNAV_ITEMS = [
  { id: 'settings', label: 'Settings' },
  { id: 'onboarding', label: 'Onboarding' },
];

export const SUPERADMIN_SUBNAV_ITEMS = [{ id: 'tenants', label: 'Tenants' }];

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

export function getSubnavItems(isAdmin, isSuperAdmin) {
  // A superadmin session isn't scoped to any tenant, so none of the
  // tenant-data screens apply — it only sees the tenant registry itself.
  if (isSuperAdmin) return SUPERADMIN_SUBNAV_ITEMS;
  return isAdmin ? [...SUBNAV_ITEMS, ...ADMIN_SUBNAV_ITEMS] : SUBNAV_ITEMS;
}

export function getCommandPaletteItems({ isAdmin, isSuperAdmin, go, goEvents, toggleTheme, refresh }) {
  const items = getSubnavItems(isAdmin, isSuperAdmin).map((item) => ({
    id: item.id,
    label: item.label,
    group: 'Console',
    onSelect: () => go(item.id),
  }));
  const actions = [];
  if (typeof toggleTheme === 'function') actions.push({ id: 'toggle-theme', label: 'Toggle theme', group: 'Actions', onSelect: toggleTheme });
  if (isSuperAdmin) return [...items, ...actions]; // no tenant-scoped event queue to jump to
  if (typeof refresh === 'function') actions.unshift({ id: 'refresh', label: 'Refresh data', group: 'Actions', onSelect: refresh });
  items.push(
    { id: 'attention', label: 'Attention queue', group: 'Control loop', onSelect: () => goEvents('attention') },
    { id: 'failed', label: 'Failed events', group: 'Control loop', onSelect: () => goEvents('failed') },
  );
  return [...items, ...actions];
}
