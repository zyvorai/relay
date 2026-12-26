// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Replay stages. There is deliberately no "act" stage: re-running an action is what the
// idempotency key forbids, and the dead-letter queue already replays a stuck action job
// under the same key. A stage here can never execute anything on its own.
const (
	ReplayNotify  = "notify"  // send the notification again; nothing else changes
	ReplayRestart = "restart" // accept a fresh, linked event so the whole loop runs again
)

type replayKey struct{}

// withReplay marks a context as carrying a replayed send, which must not move event state.
func withReplay(ctx context.Context) context.Context {
	return context.WithValue(ctx, replayKey{}, true)
}

func isReplay(ctx context.Context) bool { v, _ := ctx.Value(replayKey{}).(bool); return v }

// ErrReplayRefused is returned for a replay the rules do not allow; the message says why.
var ErrReplayRefused = errors.New("replay refused")

// ReplayResult describes what a replay did.
type ReplayResult struct {
	Stage     string        `json:"stage"`
	EventID   string        `json:"event_id"`
	NewEvent  *domain.Event `json:"new_event,omitempty"`
	Notified  []string      `json:"channels,omitempty"`
	Duplicate bool          `json:"duplicate,omitempty"`
}

// ReplayEvent re-drives an event from a chosen stage. Every replay needs a reason and is written
// to the event's audit trail with the actor, so a repeated page or a re-run incident is never
// mistaken for the original.
//
//   - notify re-sends the policy's initial notifications. It does not touch state, approvals,
//     acknowledgements or the escalation timer.
//   - restart accepts a new event copied from this one, linked by correlation id and a
//     replayed_from field. The new event goes through the policy, the payload schema and the
//     approval tier like any other, so it cannot act without the approval the policy demands. It
//     is allowed only for a finished event (terminal or escalated) so one incident never runs
//     twice at the same time.
func (s *Service) ReplayEvent(ctx context.Context, tenant, id, stage, reason, actor string) (ReplayResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ReplayResult{}, fmt.Errorf("%w: a reason is required", ErrReplayRefused)
	}
	if len(reason) > 500 {
		return ReplayResult{}, fmt.Errorf("%w: reason is longer than 500 characters", ErrReplayRefused)
	}
	e, err := s.Store.GetEvent(ctx, tenant, id)
	if err != nil {
		return ReplayResult{}, err
	}
	switch stage {
	case ReplayNotify:
		return s.replayNotify(ctx, e, reason, actor)
	case ReplayRestart:
		return s.replayRestart(ctx, e, reason, actor)
	default:
		return ReplayResult{}, fmt.Errorf("%w: stage must be %q or %q", ErrReplayRefused, ReplayNotify, ReplayRestart)
	}
}

func (s *Service) replayNotify(ctx context.Context, e domain.Event, reason, actor string) (ReplayResult, error) {
	p, err := s.policy(ctx, e)
	if err != nil {
		return ReplayResult{}, fmt.Errorf("%w: no policy matches this event, so there is no one to notify", ErrReplayRefused)
	}
	chs := p.InitialChannels
	if len(chs) == 0 {
		chs = []string{"fcm"}
	}
	now := s.Now()
	// The notification idempotency key includes the step, so a unique step is what makes this a
	// new send instead of a recognised duplicate; two clicks within one second still collapse.
	step := int(now.Unix())
	for _, ch := range chs {
		j := domain.Job{
			ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "notify_initial", RunAt: now, Max: 6, Status: "pending",
			Payload: map[string]any{"channel": ch, "step": step, "replay": true}, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.Store.ScheduleJob(ctx, j); err != nil {
			return ReplayResult{}, err
		}
	}
	s.audit(ctx, e.TenantID, e.ID, "replay", "notify", actor, "Notification replayed: "+reason, map[string]any{"channels": chs, "reason": reason})
	return ReplayResult{Stage: ReplayNotify, EventID: e.ID, Notified: chs}, nil
}

func (s *Service) replayRestart(ctx context.Context, e domain.Event, reason, actor string) (ReplayResult, error) {
	if !domain.IsTerminalState(e.State) && e.State != domain.StateEscalated {
		return ReplayResult{}, fmt.Errorf("%w: the event is still %s; restart is for finished events so one incident does not run twice at once", ErrReplayRefused, e.State)
	}
	data := map[string]any{}
	for k, v := range e.Data {
		data[k] = v
	}
	data["replayed_from"] = e.ID
	data["replay_reason"] = reason
	tags := map[string]string{}
	for k, v := range e.Tags {
		tags[k] = v
	}
	tags["replayed_from"] = e.ID

	n := domain.Event{
		TenantID: e.TenantID, Type: e.Type, Source: e.Source, Severity: e.Severity, CorrelationID: e.CorrelationID,
		Data: data, Tags: tags,
		// Deterministic per original and second, so a double click is one restart.
		IdempotencyKey: fmt.Sprintf("replay/%s/%d", e.ID, s.Now().Unix()),
	}
	out, created, err := s.AcceptEvent(ctx, n)
	if err != nil {
		return ReplayResult{}, err
	}
	s.audit(ctx, e.TenantID, e.ID, "replay", "restart", actor, "Event restarted as "+out.ID+": "+reason, map[string]any{"new_event_id": out.ID, "reason": reason})
	return ReplayResult{Stage: ReplayRestart, EventID: e.ID, NewEvent: &out, Duplicate: !created}, nil
}
