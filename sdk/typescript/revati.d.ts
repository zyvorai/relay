// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

export interface RevatiEvent {
  id?: string;
  type: string;
  source?: string;
  severity?: string;
  state?: string;
  idempotency_key?: string;
  correlation_id?: string;
  data?: Record<string, unknown>;
  tags?: Record<string, string>;
  occurred_at?: string;
}

export class RevatiError extends Error {
  status: number;
  body: Record<string, unknown>;
}

export interface RevatiOptions {
  retries?: number;
  timeoutMs?: number;
  fetch?: typeof fetch;
  sleep?: (ms: number) => Promise<void>;
}

export class Revati {
  constructor(baseUrl: string, token?: string, opts?: RevatiOptions);
  accept(ev: RevatiEvent): Promise<{ event: RevatiEvent; created: boolean; duplicate: boolean }>;
  event(id: string): Promise<{ event: RevatiEvent; timeline: unknown[]; notifications: unknown[]; actions: unknown[]; verifications: unknown[]; approvals: unknown[] }>;
  events(limit?: number): Promise<RevatiEvent[]>;
  ack(id: string, decision?: 'acknowledge' | 'approve' | 'reject', note?: string): Promise<unknown>;
  replay(id: string, stage: 'notify' | 'restart', reason: string): Promise<unknown>;
}

export function verifyWebhook(
  secret: string,
  headers: Record<string, string> | Headers,
  body: string | Buffer,
  nowSec?: number,
  toleranceSec?: number,
): true;
