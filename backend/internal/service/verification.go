// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"github.com/zyvorai/zyvor-revati/backend/internal/verify"
)

// MaxVerifyDeadline bounds a policy's verification deadline.
const MaxVerifyDeadline = 7 * 24 * 3600

// MinVerifyDeadline keeps a deadline from firing before a gateway could plausibly answer.
const MinVerifyDeadline = 5

// processAutoVerify checks an executed action's outcome against the signals the event
// names: one probe, or several that must reach a quorum, optionally holding for a
// stability window. It never marks anything verified without evidence.
func (s *Service) processAutoVerify(ctx context.Context, j domain.Job) error {
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	// Nothing left to verify once the event has ended or is being rolled back (a deadline or an
	// operator got there first, or an old job was replayed from the DLQ).
	if domain.IsTerminalState(e.State) || e.State == domain.StateCompensating {
		return nil
	}
	ctx = trace.WithHeader(ctx, e.Tags[trace.TagKey])
	if b, ok := e.Data["verification_fail"].(bool); ok && b {
		return errors.New("simulated verification timeout")
	}
	actionID := mapString(j.Payload, "action_id", "")

	plan, ok, perr := verify.PlanFromEvent(e.Data, s.VerifyProbeURLFor(j.TenantID))
	if perr != nil {
		return perr // visible: retried, then recorded as a failed verification with this text
	}
	if !ok {
		// PoV / demo path: delay-based auto_verify with synthetic evidence (not production telemetry).
		v := domain.Verification{TenantID: j.TenantID, EventID: j.EventID, ActionID: actionID, Verifier: "revati-demo-telemetry", State: "verified",
			Evidence: map[string]any{"signal": "controller.state", "observed": "expected_state"}, ObservedAt: s.Now()}
		_, err = s.Verify(ctx, v)
		return err
	}

	out := plan.Run(ctx, s.VerifyHTTP)
	since := mapTime(j.Payload, "stable_since")
	if !out.Met() {
		if !since.IsZero() {
			// The signals agreed once and then did not hold: the outcome did not stick.
			return s.failVerification(ctx, e, actionID, "revati-http-probe", "Signals agreed, then stopped agreeing within the stability window",
				mergeEvidence(out.Evidence(), map[string]any{"stable_since": since.UTC().Format(time.RFC3339), "stable_required_seconds": plan.Stable.Seconds()}),
				"the outcome did not hold: "+out.Summary())
		}
		return errors.New(out.Summary())
	}

	if plan.Stable > 0 {
		if since.IsZero() {
			// First agreement: confirm it still holds after the window before calling it verified.
			now := s.Now()
			s.audit(ctx, j.TenantID, j.EventID, "verification", "pending_stable", "system",
				fmt.Sprintf("Signals agree (%d of %d); confirming they hold for %s", out.Passed, len(out.Signals), plan.Stable), out.Evidence())
			return s.Store.ScheduleJob(ctx, domain.Job{ID: domain.NewID("job"), TenantID: j.TenantID, EventID: j.EventID, Kind: "auto_verify",
				RunAt: now.Add(plan.Stable), Max: 3, Status: "pending", CreatedAt: now, UpdatedAt: now,
				Payload: map[string]any{"action_id": actionID, "stable_since": now.UTC().Format(time.RFC3339Nano)}})
		}
		if held := s.Now().Sub(since); held < plan.Stable {
			return fmt.Errorf("stability window not over yet (%s of %s)", held.Round(time.Second), plan.Stable)
		}
	}

	evidence := out.Evidence()
	if len(out.Signals) == 1 { // keep the single-probe evidence shape existing consumers read
		sig := out.Signals[0]
		evidence["probe_url"], evidence["status_code"], evidence["body_snippet"], evidence["matched_value"] = sig.URL, sig.Status, sig.Snippet, sig.Observed
		if spec := plan.Specs[0]; spec.JSONPath != "" {
			evidence["matched_path"] = spec.JSONPath
		}
	}
	if !since.IsZero() {
		evidence["stable_since"] = since.UTC().Format(time.RFC3339)
		evidence["stable_for_seconds"] = int(s.Now().Sub(since).Seconds())
	}
	_, err = s.Verify(ctx, domain.Verification{TenantID: j.TenantID, EventID: j.EventID, ActionID: actionID, Verifier: "revati-http-probe",
		State: "verified", ObservedAt: s.Now(), Evidence: evidence})
	return err
}

// failVerification records a failed verification as evidence and hands it to the
// rollback-or-fail logic.
func (s *Service) failVerification(ctx context.Context, e domain.Event, actionID, verifier, msg string, evidence map[string]any, reason string) error {
	if domain.IsTerminalState(e.State) || e.State == domain.StateCompensating {
		return nil
	}
	if err := s.Store.CreateVerification(ctx, domain.Verification{ID: domain.NewID("ver"), TenantID: e.TenantID, EventID: e.ID, ActionID: actionID,
		Verifier: verifier, State: "failed", ObservedAt: s.Now(), Evidence: evidence}); err != nil {
		return err
	}
	s.audit(ctx, e.TenantID, e.ID, "verification", "failed", "system", msg, evidence)
	return s.handleVerificationFailure(ctx, e, actionID, reason)
}

func mergeEvidence(a, b map[string]any) map[string]any {
	out := make(map[string]any, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

// mapTime reads an RFC 3339 timestamp from a job payload; zero when absent or malformed.
func mapTime(m map[string]any, key string) time.Time {
	s, _ := m[key].(string)
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// scheduleVerifyDeadline queues the check that fires when an executed action's outcome is
// still unverified after the policy's deadline.
func (s *Service) scheduleVerifyDeadline(ctx context.Context, a domain.ActionIntent, p domain.Policy) error {
	if p.VerifyDeadlineSeconds <= 0 || a.Kind != "" {
		return nil
	}
	now := s.Now()
	return s.Store.ScheduleJob(ctx, domain.Job{ID: domain.NewID("job"), TenantID: a.TenantID, EventID: a.EventID, Kind: "verify_deadline",
		RunAt: now.Add(time.Duration(p.VerifyDeadlineSeconds) * time.Second), Max: 3, Status: "pending", CreatedAt: now, UpdatedAt: now,
		Payload: map[string]any{"action_id": a.ID, "deadline_seconds": p.VerifyDeadlineSeconds}})
}

// processVerifyDeadline fires when the deadline passes. If the outcome was verified (or the
// event ended some other way) in the meantime it does nothing; otherwise an unverified
// outcome past its deadline counts as a failed verification.
func (s *Service) processVerifyDeadline(ctx context.Context, j domain.Job) error {
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	if domain.IsTerminalState(e.State) || e.State == domain.StateCompensating {
		return nil
	}
	secs := intValue(j.Payload["deadline_seconds"])
	return s.failVerification(ctx, e, mapString(j.Payload, "action_id", ""), "revati-deadline",
		fmt.Sprintf("Outcome was not verified within %ds of the action executing", secs),
		map[string]any{"deadline_seconds": secs, "state_at_deadline": e.State},
		fmt.Sprintf("verification deadline of %ds exceeded", secs))
}
