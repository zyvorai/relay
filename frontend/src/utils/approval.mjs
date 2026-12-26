// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for approval tiers (policy form, event detail, impact panel).
// No React, no DOM — unit tested in tests/approval.test.mjs.

export const APPROVAL_TIERS = [
  { id: 'none', label: 'None', help: 'Acknowledging never runs the action.' },
  { id: 'single', label: 'Single', help: 'One operator approves, then the action runs.' },
  { id: 'dual', label: 'Dual', help: 'Two different operators must approve (four eyes). For critical actions.' },
  { id: 'auto', label: 'Auto', help: 'No human approval: Revati runs the action after notifying. Low-risk events only, never critical.' },
];

/** The tier a policy is in. A policy without one keeps the old meaning of require_approval. */
export function tierOf(policy) {
  const t = String(policy?.approval ?? '').trim().toLowerCase();
  if (APPROVAL_TIERS.some((x) => x.id === t)) return t;
  return policy?.require_approval ? 'single' : 'none';
}

export function approvalsNeeded(tier) {
  return tier === 'dual' ? 2 : tier === 'single' ? 1 : 0;
}

/** Mirror of the server's rule, so the form can explain before the save is refused. '' means fine. */
export function validateTier({ tier, severities = [] }) {
  if (tier !== 'auto') return '';
  const list = severities.map((s) => String(s).trim().toLowerCase()).filter(Boolean);
  if (!list.length) return 'Auto approval must list its severities explicitly: an empty list would include critical events.';
  if (list.includes('critical') || list.includes('*')) return 'Auto approval is not allowed for critical events. Remove critical from the severities, or use Single or Dual.';
  return '';
}

/**
 * Where an event stands on approvals.
 * approvals: [{ actor }], user: the signed-in username.
 */
export function approvalState({ tier, approvals = [], user = '' }) {
  const needed = approvalsNeeded(tier);
  const actors = approvals.map((a) => a.actor);
  const have = actors.length;
  const youApproved = !!user && actors.includes(user);
  const remaining = Math.max(0, needed - have);
  return {
    tier,
    needed,
    have,
    actors,
    remaining,
    youApproved,
    complete: needed > 0 && remaining === 0,
    // You can approve unless you already did on a tier that needs someone else too.
    canApprove: needed > 0 && !(youApproved && remaining > 0) && remaining > 0,
  };
}

/** Text for the approve button. */
export function approveButtonLabel(state) {
  if (state.tier === 'dual') {
    if (state.youApproved && state.remaining > 0) return 'You approved. Waiting for another person';
    return `Approve (${state.have + 1} of ${state.needed})`;
  }
  return 'Approve & execute';
}

/** One line for the event page when more than one approval is involved. '' when there is nothing to say. */
export function approvalProgressLine(state) {
  if (state.tier !== 'dual') return '';
  if (state.complete) return `Approved by ${state.actors.join(' and ')}.`;
  if (!state.have) return 'Needs two different operators to approve.';
  return `${state.have} of ${state.needed} approved (${state.actors.join(', ')}). Needs one more person.`;
}
