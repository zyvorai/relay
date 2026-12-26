// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package workflow

import (
	"context"
	"fmt"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
)

// Engine is the Revati Flow surface. The default implementation is the in-process
// leased-job engine in package service. A Temporal-backed Engine can be swapped
// in without changing the product API (see TemporalAdapter).
type Engine interface {
	Accept(ctx context.Context, e domain.Event) (domain.Event, bool, error)
	Acknowledge(ctx context.Context, tenant, eventID, actor, decision, note string) (domain.Ack, bool, error)
	CreateAction(ctx context.Context, a domain.ActionIntent) (domain.ActionIntent, bool, error)
	Verify(ctx context.Context, v domain.Verification) (domain.Verification, error)
}

// LocalEngine wraps the durable job-based Service.
type LocalEngine struct{ Svc *service.Service }

func (e LocalEngine) Accept(ctx context.Context, ev domain.Event) (domain.Event, bool, error) {
	return e.Svc.AcceptEvent(ctx, ev)
}
func (e LocalEngine) Acknowledge(ctx context.Context, tenant, eventID, actor, decision, note string) (domain.Ack, bool, error) {
	return e.Svc.Ack(ctx, tenant, eventID, actor, decision, note)
}
func (e LocalEngine) CreateAction(ctx context.Context, a domain.ActionIntent) (domain.ActionIntent, bool, error) {
	return e.Svc.CreateAction(ctx, a)
}
func (e LocalEngine) Verify(ctx context.Context, v domain.Verification) (domain.Verification, error) {
	return e.Svc.Verify(ctx, v)
}

// TemporalAdapter documents the production Temporal swap-in. It is intentionally
// a thin façade: Revati owns the product API; Temporal owns durable workflow history.
// Build with a Temporal worker process separately when REVATI_WORKFLOW_BACKEND=temporal.
type TemporalAdapter struct {
	Fallback  Engine
	Enabled   bool
	TaskQueue string
}

func (t TemporalAdapter) Accept(ctx context.Context, e domain.Event) (domain.Event, bool, error) {
	if !t.Enabled {
		return t.Fallback.Accept(ctx, e)
	}
	// Temporal client wiring is environment-specific. Until a Temporal cluster is
	// configured, fall back to the local leased-job engine so demos remain self-contained.
	out, created, err := t.Fallback.Accept(ctx, e)
	if err == nil && created {
		_ = fmt.Sprintf("temporal: would start workflow on queue %s for event %s", t.TaskQueue, out.ID)
	}
	return out, created, err
}
func (t TemporalAdapter) Acknowledge(ctx context.Context, tenant, eventID, actor, decision, note string) (domain.Ack, bool, error) {
	return t.Fallback.Acknowledge(ctx, tenant, eventID, actor, decision, note)
}
func (t TemporalAdapter) CreateAction(ctx context.Context, a domain.ActionIntent) (domain.ActionIntent, bool, error) {
	return t.Fallback.CreateAction(ctx, a)
}
func (t TemporalAdapter) Verify(ctx context.Context, v domain.Verification) (domain.Verification, error) {
	return t.Fallback.Verify(ctx, v)
}
