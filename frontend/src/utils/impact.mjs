// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure formatting for the "Review impact" panel (the response of POST /v1/events/{id}/dry-run).
// No React, no DOM — unit tested in tests/impact.test.mjs.

const compact = (v) => {
  try {
    const s = JSON.stringify(v);
    return s && s !== '{}' ? s : '';
  } catch {
    return '';
  }
};

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`;

/** One line describing how the outcome will be judged. */
export function verificationLine(v) {
  if (!v) return 'Unknown.';
  if (v.error) return `The verification plan is invalid and cannot succeed: ${v.error}`;
  let line;
  if (v.mode === 'probe') {
    const n = v.signals || 1;
    line = n > 1 ? `Revati checks ${plural(n, 'signal', 'signals')}; ${v.quorum} must agree.` : 'Revati checks one telemetry signal.';
    if (v.stable_seconds > 0) line += ` They must still agree after ${v.stable_seconds}s.`;
  } else if (v.mode === 'demo') {
    line = 'A synthetic check (demo only), not real telemetry.';
  } else {
    line = 'A person must verify the outcome.';
  }
  if (v.deadline_seconds > 0) line += ` Unverified after ${v.deadline_seconds}s counts as failed.`;
  return line;
}

/** The rollback line: whether and how the action is undone. */
export function rollbackLine(r) {
  if (!r?.available) return 'No. Nothing will undo this action automatically.';
  const where = r.target ? ` on ${r.target}` : '';
  const from = r.source === 'event' ? "the event's own inverse" : "the policy's rollback";
  return `Yes. If verification fails, ${r.command}${where} runs automatically (${from}).`;
}

/** Who has to approve, in words. */
export function approvalLine(a) {
  if (!a) return 'No approval step: acknowledging does not run the action.';
  if (a.mode === 'auto') return 'Nobody: this policy approves automatically after notifying.';
  if (!a.required) return 'No approval step: acknowledging does not run the action.';
  if (a.mode === 'dual' || a.needed > 1) {
    const done = (a.approvers || []).length;
    if (!done) return 'Two different operators must approve before the action runs.';
    return `Two different operators must approve; ${done} so far (${a.approvers.join(', ')}).`;
  }
  return 'One operator must approve before the action runs.';
}

/**
 * Turn a preview into display sections: [{ title, lines: string[], tone }].
 * tone: 'info' (neutral), 'good', 'warn'. Warnings come last.
 */
export function impactSections(preview) {
  if (!preview) return [];
  const out = [];
  const a = preview.action;
  if (a) {
    const lines = [`${a.command} on ${a.target}`];
    const p = compact(a.payload);
    if (p) lines.push(p);
    if (a.source === 'existing') lines.push('This action has already been created for the event.');
    out.push({ title: 'What will run', lines, tone: 'info' });
  } else {
    out.push({ title: 'What will run', lines: ['Nothing: this event has no recommended action.'], tone: 'warn' });
  }

  const g = preview.gateway || {};
  if (a) {
    if (g.supported) {
      const lines = [];
      if (g.summary) lines.push(g.summary);
      for (const x of g.affected || []) lines.push([x.kind, x.id].filter(Boolean).join(' ') + (x.change ? `: ${x.change}` : ''));
      for (const w of g.warnings || []) lines.push(`Warning: ${w}`);
      if (g.message) lines.push(g.message);
      if (!lines.length) lines.push('The gateway answered but listed nothing it would change.');
      out.push({ title: 'What it will touch', lines, tone: g.warnings?.length || g.message ? 'warn' : 'info' });
    } else {
      out.push({ title: 'What it will touch', lines: [g.message || 'Unknown: the gateway cannot preview this action.'], tone: 'warn' });
    }
  }

  const rb = preview.rollback;
  out.push({ title: 'Can it be undone', lines: [rollbackLine(rb)], tone: rb?.available ? 'good' : 'warn' });
  out.push({ title: 'How success is verified', lines: [verificationLine(preview.verification)], tone: preview.verification?.error ? 'warn' : 'info' });
  out.push({ title: 'Who approves', lines: [approvalLine(preview.approval)], tone: 'info' });

  if (preview.warnings?.length) out.push({ title: 'Heads up', lines: preview.warnings, tone: 'warn' });
  return out;
}
