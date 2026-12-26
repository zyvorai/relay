// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"github.com/zyvorai/zyvor-revati/backend/internal/verify"
)

// ActionPreview is what an approver should see before approving: what would run, what
// it would touch, whether it can be undone, how success will be judged and who must
// sign off. Building it changes nothing: no action is created, no state moves.
type ActionPreview struct {
	EventID    string `json:"event_id"`
	EventState string `json:"event_state"`

	Action       *PreviewedAction    `json:"action,omitempty"`
	Approval     ApprovalSummary     `json:"approval"`
	Rollback     RollbackSummary     `json:"rollback"`
	Verification VerificationSummary `json:"verification"`
	Gateway      GatewaySummary      `json:"gateway"`
	// Warnings are things Revati itself notices (no rollback, nothing forcing verification, ...).
	Warnings []string `json:"warnings"`
}

type PreviewedAction struct {
	Target  string         `json:"target"`
	Command string         `json:"command"`
	Payload map[string]any `json:"payload"`
	// Source is "recommended_action" (not created yet) or "existing" (already created).
	Source string `json:"source"`
}

type ApprovalSummary struct {
	Mode     string `json:"mode"` // none | single | dual | auto
	Required bool   `json:"required"`
	// Needed is how many different people must approve; Approvers are those who already have.
	Needed    int      `json:"needed"`
	Approvers []string `json:"approvers"`
}

type RollbackSummary struct {
	Available bool   `json:"available"`
	Command   string `json:"command,omitempty"`
	Target    string `json:"target,omitempty"`
	Source    string `json:"source,omitempty"` // event | policy
}

type VerificationSummary struct {
	// Mode is probe (Revati checks telemetry), operator (a person must verify) or demo (synthetic, PoV only).
	Mode            string  `json:"mode"`
	Signals         int     `json:"signals,omitempty"`
	Quorum          int     `json:"quorum,omitempty"`
	StableSeconds   float64 `json:"stable_seconds,omitempty"`
	DeadlineSeconds int     `json:"deadline_seconds,omitempty"`
	Error           string  `json:"error,omitempty"` // the event asks for a verification plan that cannot work
}

type GatewaySummary struct {
	Supported    bool              `json:"supported"`
	WouldExecute bool              `json:"would_execute"`
	Summary      string            `json:"summary,omitempty"`
	Affected     []action.Affected `json:"affected,omitempty"`
	Warnings     []string          `json:"warnings,omitempty"`
	// Message explains why there is no gateway answer (no dry-run endpoint, unreachable, ...).
	Message string `json:"message,omitempty"`
}

const previewTimeout = 10 * time.Second

// PreviewAction assembles the preview for an event's action. It asks the action gateway
// to dry-run when the target supports it; it never executes anything.
func (s *Service) PreviewAction(ctx context.Context, tenant, eventID, actor string) (ActionPreview, error) {
	e, err := s.Store.GetEvent(ctx, tenant, eventID)
	if err != nil {
		return ActionPreview{}, err
	}
	ctx = trace.WithHeader(ctx, e.Tags[trace.TagKey])
	p, _ := s.policy(ctx, e)
	out := ActionPreview{EventID: e.ID, EventState: e.State, Warnings: []string{}}

	intent, source := s.previewIntent(ctx, e)
	if intent != nil {
		out.Action = &PreviewedAction{Target: intent.Target, Command: intent.Command, Payload: intent.Payload, Source: source}
	} else {
		out.Warnings = append(out.Warnings, "This event has no recommended action, so there is nothing to approve or run.")
	}

	mode := approvalMode(p)
	out.Approval = ApprovalSummary{Mode: mode, Required: approvalsNeeded(mode) > 0, Needed: approvalsNeeded(mode), Approvers: []string{}}
	if have, err := s.Store.ListApprovals(ctx, tenant, eventID); err == nil {
		for _, a := range have {
			out.Approval.Approvers = append(out.Approval.Approvers, a.Actor)
		}
	}
	if mode == ApprovalAuto {
		out.Warnings = append(out.Warnings, "This policy approves automatically: no person will be asked before the action runs.")
	}

	if spec := compensationSpec(p, e); spec != nil {
		r := RollbackSummary{Available: true, Command: spec.Command, Target: spec.Target, Source: "policy"}
		if len(mapMap(mapMap(e.Data, "recommended_action"), "compensation")) > 0 && compensationFromEvent(e) {
			r.Source = "event"
		}
		if r.Target == "" && intent != nil {
			r.Target = intent.Target
		}
		out.Rollback = r
	} else {
		out.Warnings = append(out.Warnings, "No rollback is defined: if this action goes wrong, nothing will undo it automatically.")
	}

	out.Verification = s.previewVerification(e, p, &out)

	if intent != nil {
		out.Gateway = s.previewGateway(ctx, *intent)
	}
	s.audit(ctx, tenant, eventID, "action", "previewed", actor, "Action impact previewed",
		map[string]any{"supported": out.Gateway.Supported, "rollback": out.Rollback.Available, "verification": out.Verification.Mode})
	return out, nil
}

// previewIntent is the action the preview describes: one already created for the event
// (the newest forward action), else the event's recommended action. nil when there is none.
func (s *Service) previewIntent(ctx context.Context, e domain.Event) (*domain.ActionIntent, string) {
	if a, ok := s.forwardAction(ctx, e.TenantID, e.ID, ""); ok {
		return &domain.ActionIntent{ID: a.ID, TenantID: e.TenantID, EventID: e.ID, Target: a.Target, Command: a.Command, Payload: a.Payload}, "existing"
	}
	raw := mapMap(e.Data, "recommended_action")
	if len(raw) == 0 {
		return nil, ""
	}
	return &domain.ActionIntent{TenantID: e.TenantID, EventID: e.ID, Target: mapString(raw, "target", "farm-controller"),
		Command: mapString(raw, "command", "action.execute"), Payload: mapMap(raw, "payload")}, "recommended_action"
}

func compensationFromEvent(e domain.Event) bool {
	raw := mapMap(mapMap(e.Data, "recommended_action"), "compensation")
	return strings.TrimSpace(mapString(raw, "command", "")) != ""
}

func (s *Service) previewVerification(e domain.Event, p domain.Policy, out *ActionPreview) VerificationSummary {
	v := VerificationSummary{DeadlineSeconds: p.VerifyDeadlineSeconds}
	plan, ok, err := verify.PlanFromEvent(e.Data, s.VerifyProbeURLFor(e.TenantID))
	switch {
	case err != nil:
		v.Mode, v.Error = "probe", err.Error()
		out.Warnings = append(out.Warnings, "The verification plan is invalid and can never succeed: "+err.Error())
	case ok:
		v.Mode, v.Signals, v.Quorum, v.StableSeconds = "probe", len(plan.Specs), plan.Quorum, plan.Stable.Seconds()
	case p.VerifyAction:
		v.Mode = "demo"
		out.Warnings = append(out.Warnings, "No verification probe is configured: the outcome will be confirmed by a synthetic check, not real telemetry (demo/PoV only).")
	default:
		v.Mode = "operator"
		if p.VerifyDeadlineSeconds == 0 {
			out.Warnings = append(out.Warnings, "Nothing verifies this automatically and there is no deadline: the outcome stays unverified until a person records it.")
		}
	}
	return v
}

func (s *Service) previewGateway(ctx context.Context, a domain.ActionIntent) GatewaySummary {
	runner, ok := s.Action.(action.DryRunner)
	if !ok {
		return GatewaySummary{Message: "This deployment's action executor cannot preview actions."}
	}
	cctx, cancel := context.WithTimeout(ctx, previewTimeout)
	defer cancel()
	res, err := runner.DryRun(cctx, a)
	switch {
	case errors.Is(err, action.ErrDryRunUnsupported):
		return GatewaySummary{Message: "This action target has no dry-run endpoint, so Revati cannot show what it would change."}
	case err != nil:
		return GatewaySummary{Supported: true, Message: fmt.Sprintf("The gateway could not preview this action: %v", err)}
	}
	return GatewaySummary{Supported: true, WouldExecute: res.WouldExecute, Summary: res.Summary, Affected: res.Affected, Warnings: res.Warnings}
}
