// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// compensationKey is the Idempotency-Key sent to the Action Gateway for the rollback
// of a forward action. It is derived from the forward action, so asking twice for the
// same rollback can never execute it twice.
func compensationKey(forwardActionID string) string { return "comp/" + forwardActionID }

// compensationSpec chooses the rollback for an event: the inverse its own
// recommended_action carries (data.recommended_action.compensation, authored by whatever
// recommended the action and so the one that knows how to undo it) wins over the policy's
// default. An event-level rollback with no command is ignored. nil means no rollback.
func compensationSpec(p domain.Policy, e domain.Event) *domain.Compensation {
	if raw := mapMap(mapMap(e.Data, "recommended_action"), "compensation"); len(raw) > 0 {
		cmd := strings.TrimSpace(mapString(raw, "command", ""))
		target := strings.TrimSpace(mapString(raw, "target", ""))
		if cmd != "" && len(cmd) <= 200 && len(target) <= 200 {
			return &domain.Compensation{Command: cmd, Target: target, Payload: mapMap(raw, "payload")}
		}
	}
	if p.Compensation != nil && strings.TrimSpace(p.Compensation.Command) != "" {
		return p.Compensation
	}
	return nil
}

// forwardAction finds the executed forward action a failed verification refers to:
// the one named by actionID when it belongs to the event, otherwise the event's most
// recent forward (non-compensation) action.
func (s *Service) forwardAction(ctx context.Context, tenant, eventID, actionID string) (domain.ActionIntent, bool) {
	if actionID != "" {
		if a, err := s.Store.GetAction(ctx, tenant, actionID); err == nil && a.EventID == eventID && a.Kind == "" {
			return a, true
		}
	}
	actions, err := s.Store.ListActions(ctx, tenant, 500)
	if err != nil {
		return domain.ActionIntent{}, false
	}
	var best domain.ActionIntent
	found := false
	for _, a := range actions {
		if a.EventID == eventID && a.Kind == "" && (!found || a.CreatedAt.After(best.CreatedAt)) {
			best, found = a, true
		}
	}
	return best, found
}

// handleVerificationFailure is where every failed verification ends up, whether an
// operator recorded it or automatic verification ran out of attempts.
//
//   - no compensation configured, or nothing was executed to undo: the event fails
//     (the behaviour before compensation existed);
//   - compensation configured: a rollback action is created (idempotently) and queued,
//     and the event moves to compensating until it runs.
//
// It is safe to call more than once for the same failure.
func (s *Service) handleVerificationFailure(ctx context.Context, e domain.Event, actionID, reason string) error {
	if e.State == domain.StateVerified || e.State == domain.StateCompensating || e.State == domain.StateCompensated {
		return nil // a verified outcome stands; a rollback is already running or done
	}
	p, _ := s.policy(ctx, e)
	spec := compensationSpec(p, e)
	if spec == nil {
		return s.failEvent(ctx, e, "Verification failed", reason)
	}
	fwd, ok := s.forwardAction(ctx, e.TenantID, e.ID, actionID)
	if !ok || fwd.State != "executed" {
		return s.failEvent(ctx, e, "Verification failed; no executed action to roll back", reason)
	}

	target := spec.Target
	if target == "" {
		target = fwd.Target
	}
	now := s.Now()
	comp := domain.ActionIntent{
		ID: domain.NewID("act"), TenantID: e.TenantID, EventID: e.ID, Target: target, Command: spec.Command,
		IdempotencyKey: compensationKey(fwd.ID), Payload: copyMap(spec.Payload), State: "pending",
		Kind: domain.ActionKindCompensation, CompensatesActionID: fwd.ID, CreatedAt: now, UpdatedAt: now,
	}
	created, _, err := s.Store.CreateAction(ctx, comp)
	if err != nil {
		return err
	}
	if !created {
		return nil // the rollback was already requested
	}
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateCompensating, now)
	s.audit(ctx, e.TenantID, e.ID, "compensation", "requested", "system", "Verification failed; rolling the action back",
		map[string]any{"action_id": comp.ID, "compensates": fwd.ID, "command": comp.Command, "target": target, "reason": reason})
	return s.Store.ScheduleJob(ctx, domain.Job{
		ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "compensate_action", RunAt: now, Max: 8,
		Status: "pending", Payload: map[string]any{"action_id": comp.ID}, CreatedAt: now, UpdatedAt: now,
	})
}

// failEvent ends the event in the failed state with an audit trail explaining why.
func (s *Service) failEvent(ctx context.Context, e domain.Event, msg, reason string) error {
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateFailed, s.Now())
	s.audit(ctx, e.TenantID, e.ID, "workflow", "failed", "system", msg, map[string]any{"reason": reason})
	return nil
}

// processCompensate runs the rollback through the same gateway as the forward action.
func (s *Service) processCompensate(ctx context.Context, j domain.Job) error {
	a, err := s.Store.GetAction(ctx, j.TenantID, mapString(j.Payload, "action_id", ""))
	if err != nil {
		return err
	}
	if a.Kind != domain.ActionKindCompensation {
		return errors.New("compensate_action job does not point at a compensation action")
	}
	if a.State == "executed" {
		return nil // redelivered job: already done
	}
	ctx = s.traced(ctx, a.TenantID, a.EventID)
	r, err := s.Action.Execute(ctx, a)
	if err != nil {
		s.audit(ctx, a.TenantID, a.EventID, "compensation", "retrying", "system", err.Error(), map[string]any{"action_id": a.ID})
		return err
	}
	a.State = "executed"
	a.ProviderID = r.ProviderID
	a.Error = ""
	a.UpdatedAt = s.Now()
	_ = s.Store.UpdateAction(ctx, a)
	_ = s.Store.UpdateEventState(ctx, a.TenantID, a.EventID, domain.StateCompensated, s.Now())
	s.audit(ctx, a.TenantID, a.EventID, "compensation", "executed", "system", "Rollback executed by gateway",
		map[string]any{"action_id": a.ID, "compensates": a.CompensatesActionID, "provider_id": r.ProviderID})
	return nil
}

// compensationExhausted is called when the rollback job ran out of attempts. The system
// cannot undo the action, so a human must: the event fails loudly.
func (s *Service) compensationExhausted(ctx context.Context, j domain.Job, cause error) {
	if a, err := s.Store.GetAction(ctx, j.TenantID, mapString(j.Payload, "action_id", "")); err == nil {
		a.State = "failed"
		a.Error = cause.Error()
		a.UpdatedAt = s.Now()
		_ = s.Store.UpdateAction(ctx, a)
	}
	_ = s.Store.UpdateEventState(ctx, j.TenantID, j.EventID, domain.StateFailed, s.Now())
	s.audit(ctx, j.TenantID, j.EventID, "compensation", "failed", "system",
		"Rollback could not be executed; manual intervention required", map[string]any{"error": cause.Error()})
}

// autoVerifyExhausted is called when automatic verification used all its attempts
// without confirming the outcome. That is a failed verification: record it as evidence,
// then roll back or fail.
func (s *Service) autoVerifyExhausted(ctx context.Context, j domain.Job, cause error) {
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return
	}
	actionID := mapString(j.Payload, "action_id", "")
	if domain.IsTerminalState(e.State) {
		return
	}
	_ = s.Store.CreateVerification(ctx, domain.Verification{
		ID: domain.NewID("ver"), TenantID: e.TenantID, EventID: e.ID, ActionID: actionID, Verifier: "revati-auto-verify",
		State: "failed", ObservedAt: s.Now(), Evidence: map[string]any{"error": cause.Error(), "attempts": j.Attempts},
	})
	s.audit(ctx, e.TenantID, e.ID, "verification", "failed", "system", "Automatic verification did not succeed", map[string]any{"error": cause.Error()})
	if err := s.handleVerificationFailure(ctx, e, actionID, cause.Error()); err != nil {
		s.log().Error("could not handle verification failure", "tenant_id", e.TenantID, "event_id", e.ID, "error", err)
		_ = s.failEvent(ctx, e, "Verification failed", cause.Error())
	}
}

func copyMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
