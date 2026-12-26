// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure builder for the event page's "Proof of effect" card: one chain from approval to
// action to verification evidence to rollback. No React, no DOM — unit tested in tests/proof.test.mjs.

import { ago } from './reliability.mjs';
import { approvalState } from './approval.mjs';

const scalar = (v) => ['string', 'number', 'boolean'].includes(typeof v);
const short = (v, n = 90) => {
  const s = String(v);
  return s.length > n ? `${s.slice(0, n - 1)}…` : s;
};

// Evidence keys already turned into dedicated lines; the rest go through the generic fallback.
const HANDLED = new Set(['signals', 'passed', 'quorum', 'total', 'probe_url', 'status_code', 'body_snippet', 'matched_path', 'matched_value',
  'stable_since', 'stable_for_seconds', 'stable_required_seconds', 'deadline_seconds', 'state_at_deadline', 'error', 'attempts']);

/** Human lines for one verification's evidence object. */
export function evidenceLines(ev) {
  if (!ev || typeof ev !== 'object') return [];
  const lines = [];
  if (Array.isArray(ev.signals)) {
    lines.push(`${ev.passed ?? 0} of ${ev.total ?? ev.signals.length} signals agreed${ev.quorum ? ` (needed ${ev.quorum})` : ''}`);
    for (const s of ev.signals) {
      const what = s.ok ? (s.observed ? `→ ${short(s.observed, 40)}` : '') : `→ ${short(s.error || 'no match', 70)}`;
      lines.push(`${s.ok ? 'ok  ' : 'FAIL'} ${short(s.url, 60)} ${what}`.trim());
    }
  } else if (ev.probe_url) {
    const seen = ev.matched_value !== undefined && ev.matched_value !== '' ? `matched ${short(ev.matched_value, 40)}` : `status ${ev.status_code ?? '?'}`;
    lines.push(`probe ${short(ev.probe_url, 60)} → ${seen}`);
  }
  if (ev.stable_for_seconds !== undefined) lines.push(`held for ${ev.stable_for_seconds}s without changing`);
  else if (ev.stable_since) lines.push(`first agreed ${short(ev.stable_since, 30)}, then stopped agreeing`);
  if (ev.deadline_seconds !== undefined) lines.push(`deadline ${ev.deadline_seconds}s${ev.state_at_deadline ? `, event was ${ev.state_at_deadline}` : ''}`);
  if (ev.error) lines.push(`error: ${short(ev.error, 120)}`);
  if (ev.attempts !== undefined) lines.push(`after ${ev.attempts} attempts`);
  let extra = 0;
  for (const [k, v] of Object.entries(ev)) {
    if (HANDLED.has(k) || !scalar(v) || extra >= 4) continue;
    lines.push(`${k}: ${short(v, 60)}`);
    extra += 1;
  }
  return lines;
}

/**
 * detail: the GET /v1/events/{id} response. tier: the policy's approval tier. user: signed-in username.
 * Returns { verdict, headline, steps: [{ key, title, status, lines }] } where status is
 * 'ok' | 'pending' | 'fail' | 'warn' | 'info'.
 */
export function proofChain(detail, { tier = 'none', user = '', now = Date.now() } = {}) {
  const e = detail?.event || {};
  const actions = detail?.actions || [];
  const forward = actions.filter((a) => a.kind !== 'compensation');
  const rollbacks = actions.filter((a) => a.kind === 'compensation');
  const verifications = [...(detail?.verifications || [])].sort((a, b) => String(a.observed_at).localeCompare(String(b.observed_at)));
  const steps = [];

  // 1. Approval
  const ap = approvalState({ tier, approvals: detail?.approvals || [], user });
  if (tier === 'auto') {
    steps.push({ key: 'approval', title: 'Approval', status: ap.have ? 'info' : 'pending', lines: [ap.have ? 'Automatic: this policy needs no human approval.' : 'Automatic: runs after the notification is sent.'] });
  } else if (ap.needed > 0) {
    const who = ap.actors.length ? `Approved by ${ap.actors.join(' and ')}.` : 'Not approved yet.';
    const lines = [who];
    if (!ap.complete) lines.push(`${ap.remaining} more ${ap.remaining === 1 ? 'person' : 'people'} must approve${ap.needed > 1 ? ' (different from those above)' : ''}.`);
    steps.push({ key: 'approval', title: tier === 'dual' ? 'Approval (two people)' : 'Approval', status: ap.complete ? 'ok' : 'pending', lines });
  }

  // 2. Action(s)
  for (const a of forward) {
    const status = a.state === 'executed' ? 'ok' : a.state === 'failed' ? 'fail' : 'pending';
    const lines = [`${a.command} on ${a.target}`, a.state === 'executed' ? `executed${a.provider_id ? ` (${a.provider_id})` : ''}` : a.state];
    if (a.error) lines.push(`error: ${short(a.error, 100)}`);
    steps.push({ key: `action:${a.id}`, title: 'Action', status, lines });
  }

  // 3. Verification
  for (const v of verifications) {
    const lines = [`${v.verifier || 'unknown verifier'} · ${v.state}${v.observed_at ? ` · ${ago(v.observed_at, now)}` : ''}`, ...evidenceLines(v.evidence)];
    steps.push({ key: `verification:${v.id}`, title: 'Verification', status: v.state === 'verified' ? 'ok' : 'fail', lines });
  }
  const executed = forward.some((a) => a.state === 'executed');
  const settled = ['verified', 'failed', 'compensated', 'compensating'].includes(e.state);
  if (executed && !verifications.length && !settled) {
    steps.push({ key: 'verification:pending', title: 'Verification', status: 'pending', lines: ['Not verified yet: there is no evidence the action had its effect.'] });
  }

  // 4. Rollback
  for (const r of rollbacks) {
    const status = r.state === 'executed' ? 'warn' : r.state === 'failed' ? 'fail' : 'pending';
    const lines = [`${r.command} on ${r.target}${r.compensates_action_id ? `, undoing ${r.compensates_action_id}` : ''}`,
      r.state === 'executed' ? 'rolled back' : r.state === 'failed' ? 'rollback could not run' : 'rolling back'];
    if (r.error) lines.push(`error: ${short(r.error, 100)}`);
    steps.push({ key: `rollback:${r.id}`, title: 'Rollback', status, lines });
  }

  // Verdict
  let verdict = 'in_progress';
  let headline = 'In progress: the outcome is not proven yet.';
  if (e.state === 'verified') {
    verdict = 'verified';
    headline = 'Proven: the outcome was verified with evidence.';
  } else if (e.state === 'compensated') {
    verdict = 'rolled_back';
    headline = 'Rolled back: verification failed and the action was undone.';
  } else if (e.state === 'compensating') {
    verdict = 'rolling_back';
    headline = 'Rolling back: verification failed.';
  } else if (e.state === 'failed') {
    verdict = 'failed';
    headline = rollbacks.some((r) => r.state === 'failed') ? 'Failed: the rollback could not run. Manual intervention is needed.' : 'Failed: the loop did not close.';
  } else if (e.state === 'escalated') {
    verdict = 'escalated';
    headline = 'Escalated: nobody acknowledged in time.';
  }
  return { verdict, headline, steps };
}
