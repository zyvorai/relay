// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/forge"
	"github.com/zyvorai/zyvor-revati/backend/internal/metrics"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/suppress"
)

type Broadcaster struct {
	mu      sync.RWMutex
	next    int
	clients map[int]chan any
}

func NewBroadcaster() *Broadcaster { return &Broadcaster{clients: map[int]chan any{}} }
func (b *Broadcaster) Subscribe() (int, <-chan any, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	id := b.next
	ch := make(chan any, 32)
	b.clients[id] = ch
	return id, ch, func() {
		b.mu.Lock()
		if c, ok := b.clients[id]; ok {
			delete(b.clients, id)
			close(c)
		}
		b.mu.Unlock()
	}
}
func (b *Broadcaster) Publish(v any) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.clients {
		select {
		case ch <- v:
		default:
		}
	}
}

type Service struct {
	Store       store.Store
	Notify      notify.Sender
	Bus         bus.Publisher
	Action      action.Executor
	Topic       string
	Broadcaster *Broadcaster
	Now         func() time.Time
	Log         *slog.Logger
	VerifyHTTP  *http.Client // optional; tests inject httptest client
	WebhookHTTP *http.Client // optional; defaults to webhook.NewClient

	// AckLink, when set, returns the confirm-page URL and the direct-POST URL that acknowledge one
	// event for one recipient. It is nil when reply links are off (no usable signing secret).
	AckLink func(tenant, eventID, who string) (page, post string)
	// SMSReplies adds "Reply ACK <code>" to sms/whatsapp pages; set when the inbound SMS webhook is on.
	SMSReplies bool

	dispatchMu      sync.RWMutex
	decisions       map[string]forge.Decisions // tenant -> optional Forge Decision Record client; missing/nil = native-only
	verifyProbeURLs map[string]string          // tenant -> default probe URL when an event has no verification_probe
	validators      validatorCache             // compiled policy payload schemas
	whCache         webhookCache               // per-tenant enabled webhook subscriptions
}

func New(st store.Store, n notify.Sender, b bus.Publisher, a action.Executor, topic string) *Service {
	return &Service{
		Store: st, Notify: n, Bus: b, Action: a, Topic: topic,
		Broadcaster: NewBroadcaster(), Now: func() time.Time { return time.Now().UTC() },
		Log:             slog.Default(),
		decisions:       map[string]forge.Decisions{},
		verifyProbeURLs: map[string]string{},
	}
}

// SetDecisionsForTenant sets tenant's Forge Decision Record client (nil = native-only for that tenant).
func (s *Service) SetDecisionsForTenant(tenant string, d forge.Decisions) {
	s.dispatchMu.Lock()
	defer s.dispatchMu.Unlock()
	s.decisions[tenant] = d
}

// DecisionsFor returns tenant's Forge client, or nil if none configured.
func (s *Service) DecisionsFor(tenant string) forge.Decisions {
	s.dispatchMu.RLock()
	defer s.dispatchMu.RUnlock()
	return s.decisions[tenant]
}

// SetVerifyProbeURLForTenant sets tenant's default verification probe URL.
func (s *Service) SetVerifyProbeURLForTenant(tenant, url string) {
	s.dispatchMu.Lock()
	defer s.dispatchMu.Unlock()
	s.verifyProbeURLs[tenant] = url
}

// VerifyProbeURLFor returns tenant's default verification probe URL.
func (s *Service) VerifyProbeURLFor(tenant string) string {
	s.dispatchMu.RLock()
	defer s.dispatchMu.RUnlock()
	return s.verifyProbeURLs[tenant]
}

func (s *Service) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

func (s *Service) audit(ctx context.Context, tenant, eventID, kind, state, actor, msg string, details map[string]any) {
	a := domain.AuditEntry{TenantID: tenant, EventID: eventID, At: s.Now(), Kind: kind, State: state, Actor: actor, Message: msg, Details: details}
	_ = s.Store.AppendAudit(ctx, a)
	s.Broadcaster.Publish(map[string]any{"type": "audit", "event_id": eventID, "kind": kind, "state": state, "at": a.At})
	if kind == "workflow" || kind == "event" {
		metrics.StageTransitions.WithLabelValues(state).Inc()
	}
	s.announce(ctx, tenant, eventID, kind, state, details)
}
func (s *Service) policy(ctx context.Context, e domain.Event) (domain.Policy, error) {
	if e.PolicyID != "" {
		ps, err := s.Store.ListPolicies(ctx, e.TenantID)
		if err != nil {
			return domain.Policy{}, err
		}
		for _, p := range ps {
			if p.ID == e.PolicyID {
				return p, nil
			}
		}
	}
	return s.Store.MatchPolicy(ctx, e.TenantID, e.Type, e.Severity)
}

func (s *Service) AcceptEvent(ctx context.Context, e domain.Event) (domain.Event, bool, error) {
	start := time.Now()
	now := s.Now()
	if e.ID == "" {
		e.ID = domain.NewID("evt")
	}
	if e.CorrelationID == "" {
		e.CorrelationID = domain.NewID("corr")
	}
	if e.TenantID == "" {
		return e, false, errors.New("tenant required")
	}
	if e.Type == "" || e.IdempotencyKey == "" {
		return e, false, errors.New("type and idempotency_key required")
	}
	if e.Source == "" {
		e.Source = "unknown"
	}
	if e.Severity == "" {
		e.Severity = "info"
	}
	if e.State == "" {
		e.State = domain.StateAccepted
	}
	if e.Data == nil {
		e.Data = map[string]any{}
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = now
	}
	e.AcceptedAt = now
	e.UpdatedAt = now
	if p, err := s.Store.MatchPolicy(ctx, e.TenantID, e.Type, e.Severity); err == nil {
		e.PolicyID = p.ID
		if err := s.checkPayload(p, e.Data); err != nil {
			return e, false, err
		}
		if key, ok := suppress.GroupKey(p.GroupBy, e); ok {
			if e.Tags == nil {
				e.Tags = map[string]string{}
			}
			e.Tags[domain.TagGroupKey] = key
		}
	}
	j := domain.Job{ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "publish_event", RunAt: now, Max: 8, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: e.TenantID, EventID: e.ID, At: now, Kind: "event", State: "accepted", Message: "Event durably accepted", Details: map[string]any{"correlation_id": e.CorrelationID}}
	created, out, err := s.Store.CreateEvent(ctx, e, j, a)
	metrics.ObserveAccept(time.Since(start), created && err == nil)
	if err != nil {
		s.log().Error("accept failed", "tenant_id", e.TenantID, "event_id", e.ID, "correlation_id", e.CorrelationID, "error", err)
		return e, false, err
	}
	if !created {
		s.Broadcaster.Publish(map[string]any{"type": "duplicate", "event_id": out.ID, "at": now})
		s.log().Info("accept duplicate", "tenant_id", out.TenantID, "event_id", out.ID, "correlation_id", out.CorrelationID)
		return out, false, nil
	}
	s.Broadcaster.Publish(map[string]any{"type": "event", "event_id": e.ID, "state": e.State, "at": now})
	s.log().Info("accept ok", "tenant_id", e.TenantID, "event_id", e.ID, "correlation_id", e.CorrelationID, "type", e.Type)
	s.emitWebhook(ctx, out.TenantID, out.ID, "event.accepted", nil)
	return out, true, nil
}

func (s *Service) Ack(ctx context.Context, tenant, eventID, actor, decision, note string) (domain.Ack, bool, error) {
	e, err := s.Store.GetEvent(ctx, tenant, eventID)
	if err != nil {
		return domain.Ack{}, false, err
	}
	if actor == "" {
		actor = "operator"
	}
	if decision == "" {
		decision = "acknowledge"
	}
	a := domain.Ack{ID: domain.NewID("ack"), TenantID: tenant, EventID: eventID, Actor: actor, Decision: decision, Note: note, CreatedAt: s.Now()}
	created, err := s.Store.CreateAck(ctx, a)
	if err != nil {
		return a, false, err
	}
	p, _ := s.policy(ctx, e)
	mode := approvalMode(p)
	approve := strings.EqualFold(decision, "approve")
	if !created {
		// Idempotent ack replay — still honor reject onto a failed terminal state.
		if strings.EqualFold(decision, "reject") {
			_ = s.Store.UpdateEventState(ctx, tenant, eventID, domain.StateFailed, s.Now())
			s.audit(ctx, tenant, eventID, "workflow", "rejected", actor, "Operator rejected the event; action cancelled", nil)
		}
		// An approval is not a replay even when the event was acknowledged before: it is the
		// approval, or on a dual tier the second signature.
		if approve && approvalsNeeded(mode) > 0 {
			if err := s.recordApproval(ctx, e, p, mode, actor, note); err != nil {
				return a, false, err
			}
			return a, true, nil
		}
		return a, false, nil
	}
	if strings.EqualFold(decision, "reject") {
		_ = s.Store.UpdateEventState(ctx, tenant, eventID, domain.StateFailed, s.Now())
		s.audit(ctx, tenant, eventID, "ack", decision, actor, "Operator acknowledgement recorded", map[string]any{"note": note})
		s.audit(ctx, tenant, eventID, "workflow", "rejected", actor, "Operator rejected the event; action cancelled", nil)
		return a, true, nil
	}
	_ = s.Store.UpdateEventState(ctx, tenant, eventID, domain.StateAcknowledged, s.Now())
	s.audit(ctx, tenant, eventID, "ack", decision, actor, "Operator acknowledgement recorded", map[string]any{"note": note})
	if approve && approvalsNeeded(mode) > 0 {
		if err := s.recordApproval(ctx, e, p, mode, actor, note); err != nil {
			return a, true, err
		}
	}
	return a, true, nil
}

func (s *Service) openForgeDecision(ctx context.Context, e domain.Event, actor string) error {
	decisions := s.DecisionsFor(e.TenantID)
	if decisions == nil {
		return errors.New("policy decision_backend=forge but REVATI_FORGE_BASE_URL is not configured")
	}
	raw := mapMap(e.Data, "recommended_action")
	recText := fmt.Sprintf("Revati recommends %s on %s", mapString(raw, "command", "action.execute"), mapString(raw, "target", "farm-controller"))
	if v, ok := raw["command"].(string); ok && v != "" {
		recText = fmt.Sprintf("Execute %s via Action Gateway target %s", v, mapString(raw, "target", "farm-controller"))
	}
	evidence := []map[string]any{
		{"kind": "revati_event", "event_id": e.ID, "type": e.Type, "severity": e.Severity, "correlation_id": e.CorrelationID},
		{"kind": "recommended_action", "action": raw},
	}
	clientKey := fmt.Sprintf("revati/%s/%s/approve", e.TenantID, e.ID)
	rec, err := decisions.Create(ctx, forge.CreateRequest{
		Agent:              "zyvor-revati",
		Origin:             "ApprovalGated",
		Summary:            fmt.Sprintf("Revati approval for %s (%s)", e.Type, e.ID),
		RecommendationText: recText,
		Evidence:           evidence,
		ActionType:         "revati.act",
		ClientRequestID:    clientKey,
	})
	if err != nil {
		return err
	}
	_ = s.Store.MergeEventTags(ctx, e.TenantID, e.ID, map[string]string{
		domain.TagForgeDecisionRecordID: rec.ID,
		domain.TagForgeDecisionPhase:    rec.Phase,
	}, s.Now())
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateAwaitingDecision, s.Now())
	s.audit(ctx, e.TenantID, e.ID, "decision", "awaiting_forge", actor,
		"Forge Decision Record opened; human must research and freeze/attest before act",
		map[string]any{"forge_decision_record_id": rec.ID, "client_request_id": clientKey, "phase": rec.Phase})
	j := domain.Job{
		ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "poll_forge_decision",
		RunAt: s.Now().Add(2 * time.Second), Max: 60, Status: "pending",
		Payload:   map[string]any{"forge_decision_record_id": rec.ID},
		CreatedAt: s.Now(), UpdatedAt: s.Now(),
	}
	return s.Store.ScheduleJob(ctx, j)
}

func mapString(m map[string]any, k, d string) string {
	if v, ok := m[k].(string); ok && v != "" {
		return v
	}
	return d
}
func mapMap(m map[string]any, k string) map[string]any {
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	return map[string]any{}
}
func (s *Service) CreateActionFromEvent(ctx context.Context, e domain.Event) (domain.ActionIntent, bool, error) {
	raw := mapMap(e.Data, "recommended_action")
	if len(raw) == 0 {
		return domain.ActionIntent{}, false, errors.New("event has no recommended_action")
	}
	a := domain.ActionIntent{ID: domain.NewID("act"), TenantID: e.TenantID, EventID: e.ID, Target: mapString(raw, "target", "farm-controller"), Command: mapString(raw, "command", "action.execute"), IdempotencyKey: "action/" + e.ID + "/" + mapString(raw, "command", "execute"), Payload: mapMap(raw, "payload"), State: "pending", CreatedAt: s.Now(), UpdatedAt: s.Now()}
	return s.CreateAction(ctx, a)
}
func (s *Service) CreateAction(ctx context.Context, a domain.ActionIntent) (domain.ActionIntent, bool, error) {
	if a.ID == "" {
		a.ID = domain.NewID("act")
	}
	if a.IdempotencyKey == "" {
		a.IdempotencyKey = "action/" + a.EventID + "/" + a.Command
	}
	if a.State == "" {
		a.State = "pending"
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = s.Now()
	}
	a.UpdatedAt = s.Now()
	created, out, err := s.Store.CreateAction(ctx, a)
	if err != nil {
		return a, false, err
	}
	if !created {
		return out, false, nil
	}
	_ = s.Store.UpdateEventState(ctx, a.TenantID, a.EventID, domain.StateActionPending, s.Now())
	s.audit(ctx, a.TenantID, a.EventID, "action", "pending", "system", "Action intent created", map[string]any{"action_id": a.ID, "target": a.Target, "command": a.Command})
	j := domain.Job{ID: domain.NewID("job"), TenantID: a.TenantID, EventID: a.EventID, Kind: "execute_action", RunAt: s.Now(), Max: 8, Status: "pending", Payload: map[string]any{"action_id": a.ID}, CreatedAt: s.Now(), UpdatedAt: s.Now()}
	if err := s.Store.ScheduleJob(ctx, j); err != nil {
		return a, true, err
	}
	return a, true, nil
}

func (s *Service) Verify(ctx context.Context, v domain.Verification) (domain.Verification, error) {
	if v.ID == "" {
		v.ID = domain.NewID("ver")
	}
	if v.State == "" {
		v.State = "verified"
	}
	if v.ObservedAt.IsZero() {
		v.ObservedAt = s.Now()
	}
	if err := s.Store.CreateVerification(ctx, v); err != nil {
		return v, err
	}
	e, _ := s.Store.GetEvent(ctx, v.TenantID, v.EventID)
	switch v.State {
	case "verified":
		// A rollback in flight (or done) means the outcome was rejected; do not flip it back.
		if e.State != domain.StateCompensating && e.State != domain.StateCompensated {
			_ = s.Store.UpdateEventState(ctx, v.TenantID, v.EventID, domain.StateVerified, s.Now())
		}
	case "failed":
		defer func() {
			if err := s.handleVerificationFailure(ctx, e, v.ActionID, "verification recorded as failed by "+v.Verifier); err != nil {
				s.log().Error("could not handle verification failure", "tenant_id", v.TenantID, "event_id", v.EventID, "error", err)
			}
		}()
	}
	s.audit(ctx, v.TenantID, v.EventID, "verification", v.State, v.Verifier, "Action verification recorded", v.Evidence)
	return v, nil
}

func (s *Service) ProcessJob(ctx context.Context, j domain.Job) error {
	lg := s.log().With("tenant_id", j.TenantID, "event_id", j.EventID, "job_id", j.ID, "job_type", j.Kind)
	var err error
	switch j.Kind {
	case "publish_event":
		err = s.processPublish(ctx, j)
	case "notify_initial":
		err = s.processNotify(ctx, j, "initial")
	case "ack_timeout":
		err = s.processAckTimeout(ctx, j)
	case "execute_action":
		err = s.processAction(ctx, j)
	case "auto_verify":
		err = s.processAutoVerify(ctx, j)
	case "compensate_action":
		err = s.processCompensate(ctx, j)
	case "verify_deadline":
		err = s.processVerifyDeadline(ctx, j)
	case "poll_forge_decision":
		err = s.processPollForgeDecision(ctx, j)
	case "webhook_deliver":
		err = s.processWebhookDeliver(ctx, j)
	default:
		err = fmt.Errorf("unknown job kind %q", j.Kind)
	}
	if err != nil {
		lg.Warn("job failed", "error", err)
		metrics.JobProcessed.WithLabelValues(j.Kind, "error").Inc()
		return err
	}
	lg.Info("job ok")
	metrics.JobProcessed.WithLabelValues(j.Kind, "ok").Inc()
	return nil
}
func (s *Service) processPublish(ctx context.Context, j domain.Job) error {
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	// Bus publish is handled by the outbox drainer (ClaimOutbox → Bus.Publish).
	// This job advances the reliability workflow to notification.
	s.audit(ctx, e.TenantID, e.ID, "event_bus", "queued", "system", "Event queued on transactional outbox", map[string]any{"topic": s.Topic})
	p, err := s.policy(ctx, e)
	if err != nil {
		return err
	}
	if s.suppressEvent(ctx, e, p) {
		return nil // accepted and recorded; nobody is paged
	}
	chs := p.InitialChannels
	if len(chs) == 0 {
		chs = []string{"fcm"}
	}
	runAt := notifyRunAt(s.Now(), e.Severity)
	for idx, ch := range chs {
		nj := domain.Job{
			ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "notify_initial",
			RunAt: runAt, Max: 6, Status: "pending",
			Payload:   map[string]any{"channel": ch, "step": idx},
			CreatedAt: s.Now(), UpdatedAt: s.Now(),
		}
		if err := s.Store.ScheduleJob(ctx, nj); err != nil {
			return err
		}
	}
	if p.AckRequired {
		s.enterAwaitingAck(ctx, e.TenantID, e.ID)
		t := p.AckTimeoutSeconds
		if t <= 0 {
			t = 300
		}
		aj := domain.Job{
			ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "ack_timeout",
			RunAt: s.Now().Add(time.Duration(t) * time.Second), Max: max(3, p.MaxAttempts), Status: "pending",
			Payload: map[string]any{"escalation_index": 0}, CreatedAt: s.Now(), UpdatedAt: s.Now(),
		}
		return s.Store.ScheduleJob(ctx, aj)
	}
	s.audit(ctx, e.TenantID, e.ID, "workflow", "notified", "system", "Notification jobs scheduled; acknowledgement not required", nil)
	return nil
}

func (s *Service) processNotify(ctx context.Context, j domain.Job, phase string) error {
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	p, err := s.policy(ctx, e)
	if err != nil {
		return err
	}
	// Per-channel job (preferred): isolate provider failures across channels.
	if ch := mapString(j.Payload, "channel", ""); ch != "" {
		step := intValue(j.Payload["step"])
		if len(p.InitialTargets) > 0 {
			replay, _ := j.Payload["replay"].(bool)
			nctx := ctx
			if replay {
				nctx = withReplay(ctx) // a replay sends only; it never moves state or re-runs approval
			}
			if err := s.notifyTargets(nctx, e, p, ch, phase, step, j.Attempts, p.InitialTargets); err != nil {
				return err
			}
			if replay {
				return nil
			}
			if p.AckRequired {
				s.enterAwaitingAck(ctx, e.TenantID, e.ID)
			}
			s.autoApprove(ctx, e, p)
			return nil
		}
		if replay, _ := j.Payload["replay"].(bool); replay {
			// A replayed notification only sends. It must not move the event's state, re-enter
			// the ack wait or re-run auto-approval: those belong to the original run.
			return s.sendNotification(withReplay(ctx), e, p, ch, phase, step, j.Attempts)
		}
		if err := s.sendNotification(ctx, e, p, ch, phase, step, j.Attempts); err != nil {
			return err
		}
		if p.AckRequired {
			s.enterAwaitingAck(ctx, e.TenantID, e.ID)
		}
		s.autoApprove(ctx, e, p)
		return nil
	}
	// Legacy: one job fans all initial channels sequentially.
	chs := p.InitialChannels
	if len(chs) == 0 {
		chs = []string{"fcm"}
	}
	for idx, ch := range chs {
		if err := s.sendNotification(ctx, e, p, ch, phase, idx, j.Attempts); err != nil {
			return err
		}
	}
	s.autoApprove(ctx, e, p)
	if p.AckRequired {
		s.enterAwaitingAck(ctx, e.TenantID, e.ID)
		t := p.AckTimeoutSeconds
		if t <= 0 {
			t = 300
		}
		nj := domain.Job{ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "ack_timeout", RunAt: s.Now().Add(time.Duration(t) * time.Second), Max: max(3, p.MaxAttempts), Status: "pending", Payload: map[string]any{"escalation_index": 0}, CreatedAt: s.Now(), UpdatedAt: s.Now()}
		return s.Store.ScheduleJob(ctx, nj)
	}
	s.audit(ctx, e.TenantID, e.ID, "workflow", "notified", "system", "Notification complete; acknowledgement not required", nil)
	return nil
}

// enterAwaitingAck is moveWithinNotifyStage(awaiting_ack).
func (s *Service) enterAwaitingAck(ctx context.Context, tenant, eventID string) {
	s.moveWithinNotifyStage(ctx, tenant, eventID, domain.StateAwaitingAck)
}

// moveWithinNotifyStage sets notifying / awaiting_ack only while the event is still in the
// notification stage. A notification that starts or finishes after the operator already
// acknowledged, or after the action ran, must not drag the event back: that hid real progress
// and made the state lie.
func (s *Service) moveWithinNotifyStage(ctx context.Context, tenant, eventID, to string) {
	cur, err := s.Store.GetEvent(ctx, tenant, eventID)
	if err != nil {
		return
	}
	switch cur.State {
	case domain.StateAccepted, domain.StateNotifying, domain.StateAwaitingAck:
		_ = s.Store.UpdateEventState(ctx, tenant, eventID, to, s.Now())
	}
}

// notifyRunAt prioritizes critical/high over bulk advisories via earlier run_at.
func notifyRunAt(now time.Time, severity string) time.Time {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical":
		return now
	case "high":
		return now.Add(10 * time.Millisecond)
	case "medium", "warning":
		return now.Add(100 * time.Millisecond)
	default:
		// info / low / advisory bulk — slight defer so critical claims first
		return now.Add(time.Second)
	}
}
func (s *Service) sendNotification(ctx context.Context, e domain.Event, p domain.Policy, ch, phase string, step int, deliveryAttempt int) error {
	recipient := mapString(e.Data, ch+"_recipient", mapString(e.Data, "recipient", "demo-device-token"))
	return s.sendTo(ctx, e, p, ch, phase, step, deliveryAttempt, recipient, "")
}

// sendTo sends one notification to one recipient. who names the contact it is for (empty for the
// event's own recipient) and is part of the idempotency key, so a retry after a partial failure
// re-sends only to the people who were not reached.
func (s *Service) sendTo(ctx context.Context, e domain.Event, p domain.Policy, ch, phase string, step int, deliveryAttempt int, recipient, who string) error {
	vars := map[string]string{"title": fmt.Sprintf("%s · %s", strings.ToUpper(e.Severity), e.Type), "body": fmt.Sprintf("%s from %s requires attention", e.Type, e.Source)}
	if v, ok := e.Data["force_"+ch+"_failure"].(bool); ok && v {
		vars["force_fail"] = "true"
	}
	n := domain.NotificationAttempt{ID: domain.NewID("ntf"), TenantID: e.TenantID, EventID: e.ID, Channel: ch, Recipient: recipient, Template: phase, Variables: vars, IdempotencyKey: notifyKey(e.ID, ch, step, deliveryAttempt, who), Attempt: max(1, deliveryAttempt), State: "queued", Provider: ch, CreatedAt: s.Now(), UpdatedAt: s.Now()}
	created, err := s.Store.CreateNotification(ctx, n)
	if err != nil {
		return err
	}
	if !created {
		return nil
	}
	if !isReplay(ctx) {
		s.moveWithinNotifyStage(ctx, e.TenantID, e.ID, domain.StateNotifying)
	}
	// The reply links are added to the copy handed to the provider, never to the stored record:
	// anyone who can read notifications must not be able to acknowledge with what they read.
	r, err := s.Notify.Send(ctx, s.withReplyLinks(n, e, ch, who))
	if err != nil {
		_ = s.Store.UpdateNotification(ctx, e.TenantID, n.ID, "failed", r.ProviderID, err.Error(), s.Now())
		s.audit(ctx, e.TenantID, e.ID, "notification", "failed", "system", fmt.Sprintf("%s notification failed", ch), map[string]any{"channel": ch, "error": err.Error(), "correlation_id": e.CorrelationID})
		metrics.NotifyFailures.WithLabelValues(ch).Inc()
		s.log().Warn("notify failed", "tenant_id", e.TenantID, "event_id", e.ID, "correlation_id", e.CorrelationID, "channel", ch, "error", err)
		return err
	}
	_ = s.Store.UpdateNotification(ctx, e.TenantID, n.ID, r.State, r.ProviderID, "", s.Now())
	s.audit(ctx, e.TenantID, e.ID, "notification", r.State, "system", fmt.Sprintf("%s notification accepted", ch), map[string]any{"channel": ch, "provider": r.Provider, "provider_id": r.ProviderID, "contact": who})
	return nil
}
func (s *Service) processAckTimeout(ctx context.Context, j domain.Job) error {
	ok, _, err := s.Store.HasAck(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	p, err := s.policy(ctx, e)
	if err != nil {
		return err
	}
	idx := intValue(j.Payload["escalation_index"])
	if idx >= len(p.Escalations) {
		_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateEscalated, s.Now())
		s.audit(ctx, e.TenantID, e.ID, "workflow", "escalated", "system", "Acknowledgement window exhausted; event escalated", nil)
		return nil
	}
	step := p.Escalations[idx]
	if len(step.Targets) > 0 {
		if err := s.notifyTargets(ctx, e, p, step.Channel, "escalation", idx+1, j.Attempts, step.Targets); err != nil {
			return err
		}
	} else if err := s.sendNotification(ctx, e, p, step.Channel, "escalation", idx+1, j.Attempts); err != nil {
		return err
	}
	next := idx + 1
	if next < len(p.Escalations) {
		delay := p.Escalations[next].AfterSeconds
		if delay <= 0 {
			delay = 300
		}
		nj := domain.Job{ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "ack_timeout", RunAt: s.Now().Add(time.Duration(delay) * time.Second), Max: max(3, p.MaxAttempts), Status: "pending", Payload: map[string]any{"escalation_index": next}, CreatedAt: s.Now(), UpdatedAt: s.Now()}
		return s.Store.ScheduleJob(ctx, nj)
	}
	// Last escalation step sent with no ACK — terminal escalated state.
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateEscalated, s.Now())
	s.audit(ctx, e.TenantID, e.ID, "workflow", "escalated", "system", "Final escalation channel used; event escalated", map[string]any{"channel": step.Channel})
	return nil
}
func (s *Service) processAction(ctx context.Context, j domain.Job) error {
	id := mapString(j.Payload, "action_id", "")
	a, err := s.Store.GetAction(ctx, j.TenantID, id)
	if err != nil {
		return err
	}
	ctx = s.traced(ctx, a.TenantID, a.EventID)
	r, err := s.Action.Execute(ctx, a)
	if err != nil {
		a.State = "failed"
		a.Error = err.Error()
		a.UpdatedAt = s.Now()
		_ = s.Store.UpdateAction(ctx, a)
		s.audit(ctx, a.TenantID, a.EventID, "action", "failed", "system", err.Error(), map[string]any{"action_id": a.ID})
		return err
	}
	a.State = "executed"
	a.ProviderID = r.ProviderID
	a.Error = ""
	a.UpdatedAt = s.Now()
	_ = s.Store.UpdateAction(ctx, a)
	_ = s.Store.UpdateEventState(ctx, a.TenantID, a.EventID, domain.StateActionExecuted, s.Now())
	s.audit(ctx, a.TenantID, a.EventID, "action", "executed", "system", "Action executed by gateway", map[string]any{"action_id": a.ID, "provider_id": r.ProviderID})
	e, _ := s.Store.GetEvent(ctx, a.TenantID, a.EventID)
	p, _ := s.policy(ctx, e)
	if err := s.scheduleVerifyDeadline(ctx, a, p); err != nil {
		return err
	}
	if p.VerifyAction {
		_ = s.Store.UpdateEventState(ctx, a.TenantID, a.EventID, domain.StateVerifying, s.Now())
		delay := 3 * time.Second
		if v, ok := e.Data["verification_delay_seconds"]; ok {
			delay = time.Duration(intValue(v)) * time.Second
		}
		nj := domain.Job{ID: domain.NewID("job"), TenantID: a.TenantID, EventID: a.EventID, Kind: "auto_verify", RunAt: s.Now().Add(delay), Max: 3, Status: "pending", Payload: map[string]any{"action_id": a.ID}, CreatedAt: s.Now(), UpdatedAt: s.Now()}
		return s.Store.ScheduleJob(ctx, nj)
	}
	return nil
}
func (s *Service) processPollForgeDecision(ctx context.Context, j domain.Job) error {
	decisions := s.DecisionsFor(j.TenantID)
	if decisions == nil {
		return errors.New("forge decisions client not configured")
	}
	e, err := s.Store.GetEvent(ctx, j.TenantID, j.EventID)
	if err != nil {
		return err
	}
	if e.State == domain.StateFailed || e.State == domain.StateVerified ||
		e.State == domain.StateActionPending || e.State == domain.StateActionExecuted || e.State == domain.StateVerifying {
		return nil
	}
	recID := mapString(j.Payload, "forge_decision_record_id", e.ForgeDecisionID())
	if recID == "" {
		return errors.New("missing forge_decision_record_id")
	}
	rec, err := decisions.Get(ctx, recID)
	if err != nil {
		return err
	}
	_ = s.Store.MergeEventTags(ctx, e.TenantID, e.ID, map[string]string{
		domain.TagForgeDecisionRecordID: rec.ID,
		domain.TagForgeDecisionPhase:    rec.Phase,
	}, s.Now())
	if !strings.EqualFold(rec.Phase, "Frozen") {
		nj := domain.Job{
			ID: domain.NewID("job"), TenantID: e.TenantID, EventID: e.ID, Kind: "poll_forge_decision",
			RunAt: s.Now().Add(2 * time.Second), Max: 60, Status: "pending",
			Payload:   map[string]any{"forge_decision_record_id": rec.ID},
			CreatedAt: s.Now(), UpdatedAt: s.Now(),
		}
		return s.Store.ScheduleJob(ctx, nj)
	}
	if rec.Approved() {
		s.audit(ctx, e.TenantID, e.ID, "decision", "approved", "forge",
			"Forge Decision Record frozen Approved; creating action intent",
			map[string]any{"forge_decision_record_id": rec.ID, "rationale": rec.Rationale})
		_, _, err = s.CreateActionFromEvent(ctx, e)
		return err
	}
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateFailed, s.Now())
	s.audit(ctx, e.TenantID, e.ID, "decision", "rejected", "forge",
		"Forge Decision Record frozen without Approved; action cancelled",
		map[string]any{"forge_decision_record_id": rec.ID, "decision": rec.Decision, "rationale": rec.Rationale})
	s.audit(ctx, e.TenantID, e.ID, "workflow", "rejected", "forge", "Human decision did not approve action", nil)
	return nil
}

func (s *Service) RunWorker(ctx context.Context, interval time.Duration) {
	s.RunWorkerPools(ctx, DefaultWorkerPools(interval))
}

// WorkerPools configures concurrent multi-queue workers.
type WorkerPools struct {
	Interval        time.Duration
	NotifyWorkers   int
	EscalateWorkers int
	ActionWorkers   int
	WebhookWorkers  int
	OutboxWorkers   int
	BatchSize       int
	Lease           time.Duration
}

func DefaultWorkerPools(interval time.Duration) WorkerPools {
	if interval <= 0 {
		interval = 750 * time.Millisecond
	}
	return WorkerPools{
		Interval: interval, NotifyWorkers: 4, EscalateWorkers: 2, ActionWorkers: 2, WebhookWorkers: 2, OutboxWorkers: 1,
		BatchSize: 20, Lease: 30 * time.Second,
	}
}

var (
	jobKindsNotify   = []string{"publish_event", "notify_initial"}
	jobKindsEscalate = []string{"ack_timeout"}
	jobKindsAction   = []string{"execute_action", "auto_verify", "compensate_action", "verify_deadline", "poll_forge_decision"}
	jobKindsWebhook  = []string{jobWebhookDeliver}
)

// RunWorkerPools starts dedicated notify / escalate / act / outbox loops so slow
// notification providers do not head-of-line block action or verify jobs.
func (s *Service) RunWorkerPools(ctx context.Context, cfg WorkerPools) {
	if cfg.Interval <= 0 {
		cfg.Interval = 750 * time.Millisecond
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 20
	}
	if cfg.Lease <= 0 {
		cfg.Lease = 30 * time.Second
	}
	start := func(name string, n int, kinds []string) {
		if n < 1 {
			n = 1
		}
		for i := 0; i < n; i++ {
			id := i
			go func() {
				s.log().Info("worker pool started", "pool", name, "worker", id, "kinds", kinds)
				ticker := time.NewTicker(cfg.Interval)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						s.processJobBatch(ctx, kinds, cfg.BatchSize, cfg.Lease)
					}
				}
			}()
		}
	}
	start("notify", cfg.NotifyWorkers, jobKindsNotify)
	start("escalate", cfg.EscalateWorkers, jobKindsEscalate)
	start("action", cfg.ActionWorkers, jobKindsAction)
	start("webhook", cfg.WebhookWorkers, jobKindsWebhook)
	outN := cfg.OutboxWorkers
	if outN < 1 {
		outN = 1
	}
	for i := 0; i < outN; i++ {
		go func() {
			ticker := time.NewTicker(cfg.Interval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					s.drainOutbox(ctx)
				}
			}
		}()
	}
}

func (s *Service) tick(ctx context.Context) {
	s.drainOutbox(ctx)
	s.processJobBatch(ctx, nil, 20, 30*time.Second)
}

func (s *Service) processJobBatch(ctx context.Context, kinds []string, limit int, lease time.Duration) {
	jobs, err := s.Store.ClaimDueJobs(ctx, s.Now(), kinds, limit, lease)
	if err != nil {
		s.log().Warn("claim jobs failed", "error", err, "kinds", kinds)
		return
	}
	for _, j := range jobs {
		err := s.ProcessJob(ctx, j)
		if err == nil {
			_ = s.Store.CompleteJob(ctx, j.TenantID, j.ID)
			continue
		}
		if j.Attempts >= j.Max {
			_ = s.Store.DeadLetterJob(ctx, j.TenantID, j.ID, err.Error())
			s.audit(ctx, j.TenantID, j.EventID, "job", "dlq", "system", "Job moved to DLQ", map[string]any{"job": j.Kind, "error": err.Error()})
			metrics.JobProcessed.WithLabelValues(j.Kind, "dlq").Inc()
			switch j.Kind {
			case "auto_verify":
				// Unverifiable is a failed verification: roll back if the policy says how, else fail.
				s.autoVerifyExhausted(ctx, j, err)
			case "compensate_action":
				s.compensationExhausted(ctx, j, err)
			case "execute_action", "notify_initial", "poll_forge_decision":
				_ = s.Store.UpdateEventState(ctx, j.TenantID, j.EventID, domain.StateFailed, s.Now())
				s.audit(ctx, j.TenantID, j.EventID, "workflow", "failed", "system", "Critical job exhausted attempts", map[string]any{"job": j.Kind})
			}
			continue
		}
		backoff := domain.BackoffDuration(j.Attempts)
		_ = s.Store.RetryJob(ctx, j.TenantID, j.ID, s.Now().Add(backoff), err.Error())
	}
}

func (s *Service) drainOutbox(ctx context.Context) {
	now := s.Now()
	msgs, err := s.Store.ClaimOutbox(ctx, now, 20)
	if err != nil || len(msgs) == 0 {
		return
	}
	for _, m := range msgs {
		attrs := m.Attributes
		if attrs == nil {
			attrs = map[string]string{}
		}
		id, err := s.Bus.Publish(ctx, m.Topic, bus.Message{ID: m.ID, Key: attrs["idempotency_key"], Body: m.Payload, Attributes: attrs})
		if err != nil {
			metrics.OutboxPublishFailures.Inc()
			nextAttempts := m.Attempts + 1
			runAt := now.Add(domain.BackoffDuration(nextAttempts))
			_ = s.Store.RetryOutbox(ctx, m.TenantID, m.ID, nextAttempts, runAt, err.Error())
			s.log().Warn("outbox publish failed", "tenant_id", m.TenantID, "event_id", m.EventID, "outbox_id", m.ID, "correlation_id", attrs["correlation_id"], "attempts", nextAttempts, "error", err)
			continue
		}
		_ = s.Store.MarkOutboxPublished(ctx, m.TenantID, m.ID, now)
		metrics.OutboxPublished.Inc()
		s.audit(ctx, m.TenantID, m.EventID, "outbox", "published", "system", "Outbox message published", map[string]any{"outbox_id": m.ID, "provider_id": id, "correlation_id": attrs["correlation_id"]})
		s.log().Info("outbox published", "tenant_id", m.TenantID, "event_id", m.EventID, "outbox_id", m.ID, "correlation_id", attrs["correlation_id"], "provider_id", id)
	}
}

// ListDLQ / ReplayDLQ / ResolveDLQ expose dead-letter job operations.
func (s *Service) ListDLQ(ctx context.Context, tenant string, limit int) ([]domain.Job, error) {
	return s.Store.ListDeadLetterJobs(ctx, tenant, limit)
}
func (s *Service) ReplayDLQ(ctx context.Context, tenant, id string) error {
	err := s.Store.ReplayDeadLetterJob(ctx, tenant, id, s.Now())
	if err == nil {
		s.log().Info("dlq replay", "tenant_id", tenant, "job_id", id)
	}
	return err
}
func (s *Service) ResolveDLQ(ctx context.Context, tenant, id string) error {
	err := s.Store.ResolveDeadLetterJob(ctx, tenant, id)
	if err == nil {
		s.log().Info("dlq resolve", "tenant_id", tenant, "job_id", id)
	}
	return err
}

func intValue(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case json.Number:
		i, _ := x.Int64()
		return int(i)
	case string:
		i, _ := strconv.Atoi(x)
		return i
	}
	return 0
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
