// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Approval tiers. A policy picks how much human sign-off an action needs, by risk.
const (
	ApprovalNone   = "none"   // acknowledging never runs the action
	ApprovalSingle = "single" // one operator approves
	ApprovalDual   = "dual"   // two different operators approve (four eyes)
	ApprovalAuto   = "auto"   // no human approval; Revati runs it after notifying. Never for critical events
)

// approvalMode is the tier in force under policy p. A policy that does not set one keeps the
// old meaning: require_approval means single, otherwise none.
func approvalMode(p domain.Policy) string {
	switch m := strings.ToLower(strings.TrimSpace(p.Approval)); m {
	case ApprovalNone, ApprovalSingle, ApprovalDual, ApprovalAuto:
		return m
	}
	if p.RequireApproval {
		return ApprovalSingle
	}
	return ApprovalNone
}

// approvalsNeeded is how many distinct people must approve before the action runs.
func approvalsNeeded(mode string) int {
	switch mode {
	case ApprovalDual:
		return 2
	case ApprovalSingle:
		return 1
	}
	return 0
}

// ValidateApproval checks a policy's approval tier before it is saved. It returns the tier
// in effect so callers can keep require_approval in step with it.
func ValidateApproval(p domain.Policy) (mode string, err error) {
	raw := strings.ToLower(strings.TrimSpace(p.Approval))
	switch raw {
	case "", ApprovalNone, ApprovalSingle, ApprovalDual, ApprovalAuto:
	default:
		return "", fmt.Errorf("approval must be none, single, dual or auto (got %q)", p.Approval)
	}
	mode = approvalMode(p)
	if _, err := reviewPercent(p); err != nil {
		return "", err
	}
	if mode != ApprovalAuto {
		return mode, nil
	}
	// Automatic approval is for low-risk events only: it must name its severities, and none of
	// them may be critical (or a wildcard that would include it).
	if len(p.Severities) == 0 {
		return "", fmt.Errorf("approval auto must list its severities explicitly (an empty list would include critical events)")
	}
	for _, sev := range p.Severities {
		switch strings.ToLower(strings.TrimSpace(sev)) {
		case "critical", "*":
			return "", fmt.Errorf("approval auto is not allowed for critical events: remove %q from severities, or use single or dual", sev)
		}
	}
	if domain.NormalizeDecisionBackend(p.DecisionBackend) == domain.DecisionBackendForge {
		return "", fmt.Errorf("approval auto cannot be combined with the forge decision backend, which needs a human")
	}
	return mode, nil
}

// recordApproval counts actor's approval and, once enough different people have approved,
// runs the approved action. Approving twice does not count twice. Safe to repeat: the action
// itself is created idempotently, so a retry after a crash between the two steps finishes the job.
func (s *Service) recordApproval(ctx context.Context, e domain.Event, p domain.Policy, mode, actor, note string) error {
	cur, err := s.Store.GetEvent(ctx, e.TenantID, e.ID)
	if err != nil {
		return err
	}
	if domain.IsTerminalState(cur.State) || cur.State == domain.StateCompensating {
		return nil // rejected, finished or being rolled back: too late to approve
	}
	added, err := s.Store.AddApproval(ctx, domain.Approval{TenantID: e.TenantID, EventID: e.ID, Actor: actor, Note: note, CreatedAt: s.Now()})
	if err != nil {
		return err
	}
	need := approvalsNeeded(mode)
	list, err := s.Store.ListApprovals(ctx, e.TenantID, e.ID)
	if err != nil {
		return err
	}
	have := len(list)
	if added {
		actors := make([]string, 0, len(list))
		for _, a := range list {
			actors = append(actors, a.Actor)
		}
		s.audit(ctx, e.TenantID, e.ID, "approval", "approved", actor, fmt.Sprintf("Approval %d of %d", min(have, need), need),
			map[string]any{"approvers": actors, "needed": need})
	}
	if have < need {
		return nil
	}
	return s.executeApproved(ctx, e, p, actor)
}

// executeApproved runs the action an approved event is waiting for: through Forge when the
// policy delegates the decision there, otherwise directly.
func (s *Service) executeApproved(ctx context.Context, e domain.Event, p domain.Policy, actor string) error {
	if domain.NormalizeDecisionBackend(p.DecisionBackend) == domain.DecisionBackendForge {
		if err := s.openForgeDecision(ctx, e, actor); err != nil {
			s.audit(ctx, e.TenantID, e.ID, "decision", "forge_error", actor, err.Error(), nil)
			_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateFailed, s.Now())
			s.audit(ctx, e.TenantID, e.ID, "workflow", "failed", "system", "Forge decision open failed; fail-closed", nil)
			return err
		}
		return nil
	}
	if _, _, err := s.CreateActionFromEvent(ctx, e); err != nil {
		s.audit(ctx, e.TenantID, e.ID, "action", "not_created", "system", err.Error(), nil)
	}
	return nil
}

// autoApprove runs a low-risk event's recommended action without a human, once the people
// who should know have been notified. Only for policies in the auto tier (which cannot cover
// critical events). Idempotent: the action key stops a second notification creating a second action.
func (s *Service) autoApprove(ctx context.Context, e domain.Event, p domain.Policy) {
	if approvalMode(p) != ApprovalAuto || len(mapMap(e.Data, "recommended_action")) == 0 {
		return
	}
	// An agent chooses the event type and the action it recommends, so a policy that approves
	// automatically must not extend that trust to it: a person always decides.
	if e.Tags[domain.TagOrigin] == domain.OriginAgent {
		s.audit(ctx, e.TenantID, e.ID, "approval", "auto_skipped", "policy:auto",
			"Automatic approval skipped: the event was proposed by an agent, so a person must approve",
			map[string]any{"proposed_by": e.Tags[domain.TagProposedBy]})
		return
	}
	cur, err := s.Store.GetEvent(ctx, e.TenantID, e.ID)
	if err != nil || domain.IsTerminalState(cur.State) || cur.State == domain.StateCompensating {
		return // rejected or finished meanwhile
	}
	act, created, err := s.CreateActionFromEvent(ctx, cur)
	if err != nil {
		s.audit(ctx, e.TenantID, e.ID, "approval", "auto_failed", "policy:auto", err.Error(), nil)
		return
	}
	if !created {
		return
	}
	_, _ = s.Store.AddApproval(ctx, domain.Approval{TenantID: e.TenantID, EventID: e.ID, Actor: "policy:auto", Note: "approved automatically by policy", CreatedAt: s.Now()})
	s.audit(ctx, e.TenantID, e.ID, "approval", "auto", "policy:auto", "Approved automatically by policy: this risk tier needs no human approval",
		map[string]any{"action_id": act.ID, "severity": cur.Severity})
	s.sampleForReview(ctx, cur, p, act.ID)
}

// ApprovalsIncompleteError means an action was requested by hand before the policy's
// approvals were in. Only the dual tier can return it: its whole point is that no single
// person can run the action.
type ApprovalsIncompleteError struct {
	Mode       string
	Have, Need int
}

func (e *ApprovalsIncompleteError) Error() string {
	return fmt.Sprintf("this policy needs %d different approvals before the action can run (%d so far); use Approve", e.Need, e.Have)
}

// CheckManualAction guards creating an action by hand (the console's "Execute recommended
// action" or POST /v1/events/{id}/actions). Under a dual-approval policy it refuses until two
// different people have approved, so it cannot be used to skip the second signature. Other
// tiers keep their behaviour: an operator creating the action is their own decision.
func (s *Service) CheckManualAction(ctx context.Context, e domain.Event) error {
	p, _ := s.policy(ctx, e)
	mode := approvalMode(p)
	if mode != ApprovalDual {
		return nil
	}
	list, err := s.Store.ListApprovals(ctx, e.TenantID, e.ID)
	if err != nil {
		return err
	}
	if need := approvalsNeeded(mode); len(list) < need {
		return &ApprovalsIncompleteError{Mode: mode, Have: len(list), Need: need}
	}
	return nil
}
