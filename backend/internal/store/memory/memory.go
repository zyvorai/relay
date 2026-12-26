// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

type Store struct {
	mu               sync.Mutex
	events           map[string]domain.Event
	eventIdem        map[string]string
	audits           map[string][]domain.AuditEntry
	acks             map[string]domain.Ack
	approvals        map[string]domain.Approval // tenant/event/actor
	notifications    map[string]domain.NotificationAttempt
	notificationIdem map[string]string
	actions          map[string]domain.ActionIntent
	actionIdem       map[string]string
	verifications    map[string][]domain.Verification
	policies         map[string]domain.Policy
	categories       map[string]domain.Category
	tenants          map[string]domain.Tenant
	scenarios        map[string]domain.Scenario
	settings         map[string]domain.TenantSettings
	jobs             map[string]domain.Job
	duplicate        map[string]int
	outbox           map[string]domain.OutboxMessage
	inbox            map[string]struct{}
	seq              int64
	// adminAudit is deliberately NOT wiped by purgeTenantDataLocked — the
	// record that a tenant WAS purged/deleted must survive the purge itself.
	adminAudit    []domain.AdminAuditEntry
	adminAuditSeq int64
	revokedTokens map[string]time.Time     // jti -> expiresAt
	apiKeys       map[string]domain.APIKey // key id -> key (ids are globally unique)
	webhooks      map[string]domain.Webhook
	oncallDocs    map[string][]byte // tenant/kind/id -> JSON
	deliveries    map[string]domain.WebhookDelivery
}

func (s *Store) Health(_ context.Context) error { return nil }

func New() *Store {
	return &Store{
		events: map[string]domain.Event{}, eventIdem: map[string]string{}, audits: map[string][]domain.AuditEntry{}, acks: map[string]domain.Ack{}, approvals: map[string]domain.Approval{},
		notifications: map[string]domain.NotificationAttempt{}, notificationIdem: map[string]string{}, actions: map[string]domain.ActionIntent{}, actionIdem: map[string]string{},
		verifications: map[string][]domain.Verification{}, policies: map[string]domain.Policy{}, categories: map[string]domain.Category{}, tenants: map[string]domain.Tenant{}, scenarios: map[string]domain.Scenario{},
		settings: map[string]domain.TenantSettings{}, jobs: map[string]domain.Job{}, duplicate: map[string]int{},
		outbox: map[string]domain.OutboxMessage{}, inbox: map[string]struct{}{},
		revokedTokens: map[string]time.Time{},
		apiKeys:       map[string]domain.APIKey{},
		webhooks:      map[string]domain.Webhook{},
		oncallDocs:    map[string][]byte{},
		deliveries:    map[string]domain.WebhookDelivery{},
	}
}
func k(t, id string) string { return t + "/" + id }
func contains(xs []string, v string) bool {
	if len(xs) == 0 {
		return true
	}
	for _, x := range xs {
		if x == v || x == "*" {
			return true
		}
	}
	return false
}

func (s *Store) CreateEvent(_ context.Context, e domain.Event, initial domain.Job, a domain.AuditEntry) (bool, domain.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ik := k(e.TenantID, e.IdempotencyKey)
	if id, ok := s.eventIdem[ik]; ok {
		s.duplicate[e.TenantID]++
		return false, s.events[k(e.TenantID, id)], nil
	}
	s.events[k(e.TenantID, e.ID)] = e
	s.eventIdem[ik] = e.ID
	s.jobs[k(initial.TenantID, initial.ID)] = initial
	s.seq++
	a.Seq = s.seq
	s.audits[k(a.TenantID, a.EventID)] = append(s.audits[k(a.TenantID, a.EventID)], a)
	body, _ := json.Marshal(e)
	ob := domain.OutboxMessage{
		TenantID: e.TenantID, ID: domain.NewID("obx"), EventID: e.ID, Topic: "zyvor-revati-events",
		Payload: body, Attributes: map[string]string{
			"tenant": e.TenantID, "event_type": e.Type, "idempotency_key": e.IdempotencyKey,
			"correlation_id": e.CorrelationID, "event_id": e.ID,
		},
		Status: "pending", CreatedAt: e.AcceptedAt,
	}
	s.outbox[k(ob.TenantID, ob.ID)] = ob
	return true, e, nil
}
func (s *Store) GetEvent(_ context.Context, t, id string) (domain.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.events[k(t, id)]
	if !ok {
		return e, store.ErrNotFound
	}
	hydrateForgeDecision(&e)
	return e, nil
}

func hydrateForgeDecision(e *domain.Event) {
	if e.ForgeDecisionRecordID == "" && e.Tags != nil {
		e.ForgeDecisionRecordID = e.Tags[domain.TagForgeDecisionRecordID]
	}
}

func (s *Store) ListEvents(_ context.Context, t string, limit int) ([]domain.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Event{}
	for key, e := range s.events {
		if strings.HasPrefix(key, t+"/") {
			hydrateForgeDecision(&e)
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AcceptedAt.After(out[j].AcceptedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Store) ListEventsFiltered(_ context.Context, t string, f store.EventFilter, limit int) ([]domain.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Event{}
	for key, e := range s.events {
		if !strings.HasPrefix(key, t+"/") {
			continue
		}
		if !f.From.IsZero() && e.AcceptedAt.Before(f.From) {
			continue
		}
		if !f.To.IsZero() && !e.AcceptedAt.Before(f.To) {
			continue
		}
		if (f.Type != "" && e.Type != f.Type) || (f.Severity != "" && e.Severity != f.Severity) || (f.State != "" && e.State != f.State) {
			continue
		}
		hydrateForgeDecision(&e)
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AcceptedAt.After(out[j].AcceptedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Store) UpdateEventState(_ context.Context, t, id, state string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	e, ok := s.events[key]
	if !ok {
		return store.ErrNotFound
	}
	// Never regress out of terminal states (worker races after reject/verify).
	if !domain.CanTransition(e.State, state) {
		return nil
	}
	e.State = state
	e.UpdatedAt = at
	s.events[key] = e
	return nil
}

func (s *Store) MergeEventTags(_ context.Context, t, id string, tags map[string]string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	e, ok := s.events[key]
	if !ok {
		return store.ErrNotFound
	}
	if e.Tags == nil {
		e.Tags = map[string]string{}
	}
	for k, v := range tags {
		e.Tags[k] = v
	}
	if id := e.Tags[domain.TagForgeDecisionRecordID]; id != "" {
		e.ForgeDecisionRecordID = id
	}
	e.UpdatedAt = at
	s.events[key] = e
	return nil
}
func (s *Store) AppendAudit(_ context.Context, a domain.AuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	a.Seq = s.seq
	s.audits[k(a.TenantID, a.EventID)] = append(s.audits[k(a.TenantID, a.EventID)], a)
	return nil
}
func (s *Store) Timeline(_ context.Context, t, e string) ([]domain.AuditEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]domain.AuditEntry(nil), s.audits[k(t, e)]...)
	return out, nil
}
func (s *Store) CreateAck(_ context.Context, a domain.Ack) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(a.TenantID, a.EventID)
	if _, ok := s.acks[key]; ok {
		return false, nil
	}
	s.acks[key] = a
	return true, nil
}
func (s *Store) HasAck(_ context.Context, t, e string) (bool, domain.Ack, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acks[k(t, e)]
	return ok, a, nil
}
func (s *Store) AddApproval(_ context.Context, a domain.Approval) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := a.TenantID + "/" + a.EventID + "/" + a.Actor
	if _, ok := s.approvals[key]; ok {
		return false, nil
	}
	s.approvals[key] = a
	return true, nil
}
func (s *Store) ListApprovals(_ context.Context, tenant, eventID string) ([]domain.Approval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Approval{}
	prefix := tenant + "/" + eventID + "/"
	for key, a := range s.approvals {
		if strings.HasPrefix(key, prefix) {
			out = append(out, a)
		}
	}
	// Oldest first; equal timestamps fall back to the actor so the order is deterministic (the Postgres query does the same).
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].Actor < out[j].Actor
	})
	return out, nil
}
func (s *Store) CreateNotification(_ context.Context, n domain.NotificationAttempt) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ik := k(n.TenantID, n.IdempotencyKey)
	if _, ok := s.notificationIdem[ik]; ok {
		return false, nil
	}
	s.notificationIdem[ik] = n.ID
	s.notifications[k(n.TenantID, n.ID)] = n
	return true, nil
}
func (s *Store) UpdateNotification(_ context.Context, t, id, state, providerID, errMsg string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	n, ok := s.notifications[key]
	if !ok {
		return store.ErrNotFound
	}
	n.State = state
	n.ProviderID = providerID
	n.Error = errMsg
	n.UpdatedAt = at
	s.notifications[key] = n
	return nil
}
func (s *Store) ListNotifications(_ context.Context, t, eventID string) ([]domain.NotificationAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.NotificationAttempt{}
	for key, n := range s.notifications {
		if strings.HasPrefix(key, t+"/") && n.EventID == eventID {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
func (s *Store) CreateAction(_ context.Context, a domain.ActionIntent) (bool, domain.ActionIntent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ik := k(a.TenantID, a.IdempotencyKey)
	if id, ok := s.actionIdem[ik]; ok {
		return false, s.actions[k(a.TenantID, id)], nil
	}
	s.actionIdem[ik] = a.ID
	s.actions[k(a.TenantID, a.ID)] = a
	return true, a, nil
}
func (s *Store) UpdateAction(_ context.Context, a domain.ActionIntent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(a.TenantID, a.ID)
	if _, ok := s.actions[key]; !ok {
		return store.ErrNotFound
	}
	s.actions[key] = a
	return nil
}
func (s *Store) GetAction(_ context.Context, t, id string) (domain.ActionIntent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.actions[k(t, id)]
	if !ok {
		return a, store.ErrNotFound
	}
	return a, nil
}
func (s *Store) ListActions(_ context.Context, t string, limit int) ([]domain.ActionIntent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.ActionIntent{}
	for key, a := range s.actions {
		if strings.HasPrefix(key, t+"/") {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
func (s *Store) CreateVerification(_ context.Context, v domain.Verification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifications[k(v.TenantID, v.EventID)] = append(s.verifications[k(v.TenantID, v.EventID)], v)
	return nil
}
func (s *Store) ListVerifications(_ context.Context, t, e string) ([]domain.Verification, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]domain.Verification(nil), s.verifications[k(t, e)]...), nil
}
func (s *Store) PutPolicy(_ context.Context, p domain.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.DecisionBackend = domain.NormalizeDecisionBackend(p.DecisionBackend)
	s.policies[k(p.TenantID, p.ID)] = p
	return nil
}
func (s *Store) ListPolicies(_ context.Context, t string) ([]domain.Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Policy{}
	for key, p := range s.policies {
		if strings.HasPrefix(key, t+"/") {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (s *Store) MatchPolicy(_ context.Context, t, eventType, severity string) (domain.Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, p := range s.policies {
		if strings.HasPrefix(key, t+"/") && p.Enabled && contains(p.EventTypes, eventType) && contains(p.Severities, severity) {
			return p, nil
		}
	}
	return domain.Policy{}, store.ErrNotFound
}
func (s *Store) DeletePolicy(_ context.Context, t, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.policies, k(t, id))
	return nil
}
func (s *Store) PutCategory(_ context.Context, c domain.Category) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.categories[k(c.TenantID, c.ID)] = c
	return nil
}
func (s *Store) ListCategories(_ context.Context, t string) ([]domain.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Category{}
	for key, c := range s.categories {
		if strings.HasPrefix(key, t+"/") {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (s *Store) GetCategory(_ context.Context, t, id string) (domain.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.categories[k(t, id)]
	if !ok {
		return domain.Category{}, store.ErrNotFound
	}
	return c, nil
}
func (s *Store) DeleteCategory(_ context.Context, t, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.categories, k(t, id))
	return nil
}
func (s *Store) PutTenant(_ context.Context, t domain.Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tenants[t.ID] = t
	return nil
}
func (s *Store) ListTenants(_ context.Context) ([]domain.Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Tenant{}
	for _, t := range s.tenants {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func (s *Store) GetTenant(_ context.Context, id string) (domain.Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tenants[id]
	if !ok {
		return domain.Tenant{}, store.ErrNotFound
	}
	return t, nil
}

// purgeTenantDataLocked wipes every data row for tenant across all
// tenant-scoped maps. Caller must hold s.mu. Does not touch s.tenants.
func (s *Store) purgeTenantDataLocked(tenant string) {
	prefix := tenant + "/"
	for k := range s.oncallDocs {
		if strings.HasPrefix(k, prefix) {
			delete(s.oncallDocs, k)
		}
	}
	for k := range s.webhooks {
		if strings.HasPrefix(k, prefix) {
			delete(s.webhooks, k)
		}
	}
	for k := range s.deliveries {
		if strings.HasPrefix(k, prefix) {
			delete(s.deliveries, k)
		}
	}
	for id, key := range s.apiKeys {
		if key.TenantID == tenant {
			delete(s.apiKeys, id)
		}
	}
	for key := range s.events {
		if strings.HasPrefix(key, prefix) {
			delete(s.events, key)
		}
	}
	for key := range s.eventIdem {
		if strings.HasPrefix(key, prefix) {
			delete(s.eventIdem, key)
		}
	}
	for key := range s.audits {
		if strings.HasPrefix(key, prefix) {
			delete(s.audits, key)
		}
	}
	for key := range s.acks {
		if strings.HasPrefix(key, prefix) {
			delete(s.acks, key)
		}
	}
	for key := range s.approvals {
		if strings.HasPrefix(key, prefix) {
			delete(s.approvals, key)
		}
	}
	for key := range s.notifications {
		if strings.HasPrefix(key, prefix) {
			delete(s.notifications, key)
		}
	}
	for key := range s.notificationIdem {
		if strings.HasPrefix(key, prefix) {
			delete(s.notificationIdem, key)
		}
	}
	for key := range s.actions {
		if strings.HasPrefix(key, prefix) {
			delete(s.actions, key)
		}
	}
	for key := range s.actionIdem {
		if strings.HasPrefix(key, prefix) {
			delete(s.actionIdem, key)
		}
	}
	for key := range s.verifications {
		if strings.HasPrefix(key, prefix) {
			delete(s.verifications, key)
		}
	}
	for key := range s.policies {
		if strings.HasPrefix(key, prefix) {
			delete(s.policies, key)
		}
	}
	for key := range s.categories {
		if strings.HasPrefix(key, prefix) {
			delete(s.categories, key)
		}
	}
	for key := range s.scenarios {
		if strings.HasPrefix(key, prefix) {
			delete(s.scenarios, key)
		}
	}
	for key := range s.jobs {
		if strings.HasPrefix(key, prefix) {
			delete(s.jobs, key)
		}
	}
	for key := range s.outbox {
		if strings.HasPrefix(key, prefix) {
			delete(s.outbox, key)
		}
	}
	for key := range s.inbox {
		if strings.HasPrefix(key, prefix) {
			delete(s.inbox, key)
		}
	}
	delete(s.settings, tenant)
	delete(s.duplicate, tenant)
}
func (s *Store) PurgeTenantData(_ context.Context, tenant string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeTenantDataLocked(tenant)
	return nil
}
func (s *Store) DeleteTenant(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeTenantDataLocked(id)
	delete(s.tenants, id)
	return nil
}

// DeleteEventsByType deletes every event of the given types for tenant,
// plus every row that references those events (jobs, outbox messages,
// audits, acks, notifications, actions, verifications, and their
// idempotency-key indexes) — everything CreateEvent/CreateNotification/
// CreateAction wrote when the event first came in. Other events, policies,
// categories, and settings for tenant are untouched. Used for a
// category-scoped purge (see httpapi/categories.go purgeCategory), not a
// full tenant purge.
func (s *Store) DeleteEventsByType(_ context.Context, tenant string, types []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wantType := map[string]bool{}
	for _, t := range types {
		wantType[t] = true
	}
	prefix := tenant + "/"
	ids := map[string]bool{}
	for key, e := range s.events {
		if strings.HasPrefix(key, prefix) && wantType[e.Type] {
			ids[e.ID] = true
		}
	}
	return s.deleteEventIDsLocked(tenant, ids), nil
}

// deleteEventIDsLocked removes the given events of tenant plus everything that
// references them. Caller holds s.mu.
func (s *Store) deleteEventIDsLocked(tenant string, ids map[string]bool) int {
	prefix := tenant + "/"
	for id := range ids {
		key := k(tenant, id)
		if e, ok := s.events[key]; ok {
			delete(s.eventIdem, k(tenant, e.IdempotencyKey))
		}
		delete(s.events, key)
		delete(s.audits, key)
		delete(s.acks, key)
		delete(s.verifications, key)
		for ak := range s.approvals {
			if strings.HasPrefix(ak, tenant+"/"+id+"/") {
				delete(s.approvals, ak)
			}
		}
	}
	for key, j := range s.jobs {
		if strings.HasPrefix(key, prefix) && ids[j.EventID] {
			delete(s.jobs, key)
		}
	}
	for key, ob := range s.outbox {
		if strings.HasPrefix(key, prefix) && ids[ob.EventID] {
			delete(s.outbox, key)
		}
	}
	for key, n := range s.notifications {
		if strings.HasPrefix(key, prefix) && ids[n.EventID] {
			delete(s.notifications, key)
			delete(s.notificationIdem, k(tenant, n.IdempotencyKey))
		}
	}
	for key, a := range s.actions {
		if strings.HasPrefix(key, prefix) && ids[a.EventID] {
			delete(s.actions, key)
			delete(s.actionIdem, k(tenant, a.IdempotencyKey))
		}
	}
	return len(ids)
}

func (s *Store) DeleteFinishedEventsBefore(_ context.Context, cutoff time.Time, states []string, limit int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	want := map[string]bool{}
	for _, st := range states {
		want[st] = true
	}
	type ref struct {
		tenant, id string
		at         time.Time
	}
	var old []ref
	for _, e := range s.events {
		if want[e.State] && e.UpdatedAt.Before(cutoff) {
			old = append(old, ref{e.TenantID, e.ID, e.UpdatedAt})
		}
	}
	sort.Slice(old, func(i, j int) bool { return old[i].at.Before(old[j].at) })
	if limit > 0 && len(old) > limit {
		old = old[:limit]
	}
	byTenant := map[string]map[string]bool{}
	for _, r := range old {
		if byTenant[r.tenant] == nil {
			byTenant[r.tenant] = map[string]bool{}
		}
		byTenant[r.tenant][r.id] = true
	}
	n := 0
	for tenant, ids := range byTenant {
		n += s.deleteEventIDsLocked(tenant, ids)
	}
	return n, nil
}

func (s *Store) AppendAdminAudit(_ context.Context, a domain.AdminAuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.adminAuditSeq++
	a.Seq = s.adminAuditSeq
	s.adminAudit = append(s.adminAudit, a)
	return nil
}
func (s *Store) ListAdminAudit(_ context.Context, tenant string, limit int) ([]domain.AdminAuditEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.AdminAuditEntry{}
	for i := len(s.adminAudit) - 1; i >= 0 && len(out) < limit; i-- {
		a := s.adminAudit[i]
		if tenant == "" || a.TenantID == tenant {
			out = append(out, a)
		}
	}
	return out, nil
}

func (s *Store) RevokeToken(_ context.Context, jti string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revokedTokens[jti] = expiresAt
	return nil
}
func (s *Store) CreateAPIKey(_ context.Context, key domain.APIKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.apiKeys[key.ID]; ok {
		return store.ErrConflict
	}
	s.apiKeys[key.ID] = key
	return nil
}
func (s *Store) GetAPIKey(_ context.Context, id string) (domain.APIKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.apiKeys[id]
	if !ok {
		return domain.APIKey{}, store.ErrNotFound
	}
	return key, nil
}
func (s *Store) ListAPIKeys(_ context.Context, tenant string) ([]domain.APIKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.APIKey{}
	for _, key := range s.apiKeys {
		if key.TenantID == tenant {
			out = append(out, key)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
func (s *Store) RevokeAPIKey(_ context.Context, tenant, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.apiKeys[id]
	if !ok || key.TenantID != tenant {
		return store.ErrNotFound
	}
	if key.RevokedAt == nil {
		key.RevokedAt = &at
		s.apiKeys[id] = key
	}
	return nil
}
func (s *Store) TouchAPIKey(_ context.Context, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key, ok := s.apiKeys[id]; ok {
		key.LastUsedAt = &at
		s.apiKeys[id] = key
	}
	return nil
}
func (s *Store) IsTokenRevoked(_ context.Context, jti string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	expiresAt, ok := s.revokedTokens[jti]
	if !ok {
		return false, nil
	}
	if time.Now().After(expiresAt) {
		delete(s.revokedTokens, jti)
		return false, nil
	}
	return true, nil
}

func (s *Store) PutScenario(_ context.Context, sc domain.Scenario) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scenarios[k(sc.TenantID, sc.ID)] = sc
	return nil
}
func (s *Store) ListScenarios(_ context.Context, t string) ([]domain.Scenario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Scenario{}
	for key, sc := range s.scenarios {
		if strings.HasPrefix(key, t+"/") {
			out = append(out, sc)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out, nil
}
func (s *Store) GetScenario(_ context.Context, t, id string) (domain.Scenario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sc, ok := s.scenarios[k(t, id)]
	if !ok {
		return domain.Scenario{}, store.ErrNotFound
	}
	return sc, nil
}
func (s *Store) DeleteScenario(_ context.Context, t, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.scenarios, k(t, id))
	return nil
}
func (s *Store) GetTenantSettings(_ context.Context, tenant string) (domain.TenantSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.settings[tenant]
	if !ok {
		return domain.TenantSettings{}, store.ErrNotFound
	}
	return st, nil
}
func (s *Store) PutTenantSettings(_ context.Context, st domain.TenantSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings[st.TenantID] = st
	return nil
}
func (s *Store) ScheduleJob(_ context.Context, j domain.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(j.TenantID, j.ID)
	if _, ok := s.jobs[key]; ok {
		return store.ErrConflict
	}
	s.jobs[key] = j
	return nil
}
func (s *Store) ClaimDueJobs(_ context.Context, now time.Time, kinds []string, limit int, lease time.Duration) ([]domain.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kindSet := map[string]struct{}{}
	for _, knd := range kinds {
		if knd != "" {
			kindSet[knd] = struct{}{}
		}
	}
	candidates := []domain.Job{}
	for _, j := range s.jobs {
		if (j.Status == "pending" || j.Status == "retry" || j.Status == "leased") && !j.RunAt.After(now) && (j.LeaseUntil.IsZero() || j.LeaseUntil.Before(now)) {
			if len(kindSet) > 0 {
				if _, ok := kindSet[j.Kind]; !ok {
					continue
				}
			}
			candidates = append(candidates, j)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].RunAt.Equal(candidates[j].RunAt) {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].RunAt.Before(candidates[j].RunAt)
	})
	if limit > 0 && len(candidates) > limit {
		candidates = candidates[:limit]
	}
	out := []domain.Job{}
	for _, j := range candidates {
		key := k(j.TenantID, j.ID)
		j.Status = "leased"
		j.LeaseUntil = now.Add(lease)
		j.Attempts++
		j.UpdatedAt = now
		s.jobs[key] = j
		out = append(out, j)
	}
	return out, nil
}

func (s *Store) CountPendingJobs(_ context.Context, tenant string) (map[string]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int{}
	for key, j := range s.jobs {
		if tenant != "" && !strings.HasPrefix(key, tenant+"/") {
			continue
		}
		if j.Status == "pending" || j.Status == "retry" || j.Status == "leased" {
			out[j.Kind]++
		}
	}
	return out, nil
}
func (s *Store) CompleteJob(_ context.Context, t, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	j, ok := s.jobs[key]
	if !ok {
		return store.ErrNotFound
	}
	j.Status = "done"
	j.UpdatedAt = time.Now().UTC()
	j.LeaseUntil = time.Time{}
	s.jobs[key] = j
	return nil
}
func (s *Store) RetryJob(_ context.Context, t, id string, runAt time.Time, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	j, ok := s.jobs[key]
	if !ok {
		return store.ErrNotFound
	}
	j.Status = "retry"
	j.RunAt = runAt
	j.LastError = errMsg
	j.LeaseUntil = time.Time{}
	j.UpdatedAt = time.Now().UTC()
	s.jobs[key] = j
	return nil
}
func (s *Store) DeadLetterJob(_ context.Context, t, id, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	j, ok := s.jobs[key]
	if !ok {
		return store.ErrNotFound
	}
	j.Status = "dlq"
	j.LastError = errMsg
	j.LeaseUntil = time.Time{}
	j.UpdatedAt = time.Now().UTC()
	s.jobs[key] = j
	return nil
}
func (s *Store) ListDeadLetterJobs(_ context.Context, t string, limit int) ([]domain.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Job{}
	for key, j := range s.jobs {
		if !strings.HasPrefix(key, t+"/") || j.Status != "dlq" {
			continue
		}
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
func (s *Store) ReplayDeadLetterJob(_ context.Context, t, id string, runAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	j, ok := s.jobs[key]
	if !ok {
		return store.ErrNotFound
	}
	if j.Status != "dlq" && j.Status != "resolved" {
		return store.ErrConflict
	}
	j.Status = "pending"
	j.Attempts = 0
	j.RunAt = runAt
	j.LastError = ""
	j.LeaseUntil = time.Time{}
	j.UpdatedAt = time.Now().UTC()
	s.jobs[key] = j
	return nil
}
func (s *Store) ResolveDeadLetterJob(_ context.Context, t, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := k(t, id)
	j, ok := s.jobs[key]
	if !ok {
		return store.ErrNotFound
	}
	if j.Status != "dlq" {
		return store.ErrConflict
	}
	j.Status = "resolved"
	j.LeaseUntil = time.Time{}
	j.UpdatedAt = time.Now().UTC()
	s.jobs[key] = j
	return nil
}
func (s *Store) IncrementDuplicate(_ context.Context, t string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.duplicate[t]++
	return nil
}
func (s *Store) Dashboard(_ context.Context, t string) (domain.Dashboard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := domain.Dashboard{DuplicateSuppressed: s.duplicate[t]}
	recent := []domain.Event{}
	sent, good, acked, totalAck := 0, 0, 0, 0
	for key, e := range s.events {
		if !strings.HasPrefix(key, t+"/") {
			continue
		}
		d.AcceptedEvents++
		if !domain.IsTerminalState(e.State) {
			d.ActiveEvents++
		}
		if e.State == domain.StateAwaitingAck {
			d.AwaitingAck++
		}
		if e.State == domain.StateEscalated {
			d.Escalated++
		}
		if e.State == domain.StateVerified {
			d.VerifiedActions++
		}
		recent = append(recent, e)
		totalAck++
		if _, ok := s.acks[k(t, e.ID)]; ok {
			acked++
		}
	}
	for key, n := range s.notifications {
		if strings.HasPrefix(key, t+"/") {
			sent++
			if n.State == "accepted_by_provider" || n.State == "delivered" {
				good++
			}
		}
	}
	for key, j := range s.jobs {
		if strings.HasPrefix(key, t+"/") && j.Status == "dlq" {
			d.DLQ++
		}
	}
	if sent > 0 {
		d.NotificationSuccess = float64(good) * 100 / float64(sent)
	} else {
		d.NotificationSuccess = 100
	}
	if totalAck > 0 {
		d.AckRate = float64(acked) * 100 / float64(totalAck)
	}
	sort.Slice(recent, func(i, j int) bool { return recent[i].AcceptedAt.After(recent[j].AcceptedAt) })
	if len(recent) > 8 {
		recent = recent[:8]
	}
	d.RecentEvents = recent
	return d, nil
}

func (s *Store) EnqueueOutbox(_ context.Context, o domain.OutboxMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o.Status == "" {
		o.Status = "pending"
	}
	s.outbox[k(o.TenantID, o.ID)] = o
	return nil
}
func (s *Store) ClaimOutbox(_ context.Context, now time.Time, limit int) ([]domain.OutboxMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.OutboxMessage{}
	for key, o := range s.outbox {
		if o.Status != "pending" {
			continue
		}
		if o.NextAttemptAt != nil && o.NextAttemptAt.After(now) {
			continue
		}
		o.Status = "claiming"
		s.outbox[key] = o
		out = append(out, o)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
func (s *Store) MarkOutboxPublished(_ context.Context, tenant, id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.outbox[k(tenant, id)]
	if !ok {
		return store.ErrNotFound
	}
	o.Status = "published"
	o.PublishedAt = &at
	o.LastError = ""
	s.outbox[k(tenant, id)] = o
	return nil
}
func (s *Store) RetryOutbox(_ context.Context, tenant, id string, attempts int, runAt time.Time, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.outbox[k(tenant, id)]
	if !ok {
		return store.ErrNotFound
	}
	o.Status = "pending"
	o.Attempts = attempts
	o.NextAttemptAt = &runAt
	o.LastError = errMsg
	s.outbox[k(tenant, id)] = o
	return nil
}
func (s *Store) CountPendingOutbox(_ context.Context, tenant string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for key, o := range s.outbox {
		if strings.HasPrefix(key, tenant+"/") && o.Status == "pending" {
			n++
		}
	}
	return n, nil
}
func (s *Store) ClaimInbox(_ context.Context, tenant, consumer, messageKey, eventID string, at time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := tenant + "/" + consumer + "/" + messageKey
	if _, ok := s.inbox[key]; ok {
		return false, nil
	}
	s.inbox[key] = struct{}{}
	_ = eventID
	_ = at
	return true, nil
}

func whKey(tenant, id string) string { return tenant + "/" + id }

func (s *Store) PutWebhook(_ context.Context, w domain.Webhook) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.webhooks[whKey(w.TenantID, w.ID)] = w
	return nil
}
func (s *Store) GetWebhook(_ context.Context, tenant, id string) (domain.Webhook, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.webhooks[whKey(tenant, id)]
	if !ok {
		return domain.Webhook{}, store.ErrNotFound
	}
	return w, nil
}
func (s *Store) ListWebhooks(_ context.Context, tenant string) ([]domain.Webhook, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.Webhook{}
	for _, w := range s.webhooks {
		if w.TenantID == tenant {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
func (s *Store) DeleteWebhook(_ context.Context, tenant, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.webhooks[whKey(tenant, id)]; !ok {
		return store.ErrNotFound
	}
	delete(s.webhooks, whKey(tenant, id))
	for k, d := range s.deliveries {
		if d.TenantID == tenant && d.WebhookID == id {
			delete(s.deliveries, k)
		}
	}
	return nil
}
func (s *Store) PutWebhookDelivery(_ context.Context, d domain.WebhookDelivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.deliveries[whKey(d.TenantID, d.ID)]; ok {
		d.CreatedAt = old.CreatedAt
	}
	s.deliveries[whKey(d.TenantID, d.ID)] = d
	return nil
}
func (s *Store) ListWebhookDeliveries(_ context.Context, tenant, webhookID string, limit int) ([]domain.WebhookDelivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.WebhookDelivery{}
	for _, d := range s.deliveries {
		if d.TenantID == tenant && (webhookID == "" || d.WebhookID == webhookID) {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func ocKey(tenant, kind, id string) string { return tenant + "/" + kind + "/" + id }

func (s *Store) PutOnCallDoc(_ context.Context, kind, tenant, id string, doc []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oncallDocs[ocKey(tenant, kind, id)] = append([]byte(nil), doc...)
	return nil
}
func (s *Store) GetOnCallDoc(_ context.Context, kind, tenant, id string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.oncallDocs[ocKey(tenant, kind, id)]
	if !ok {
		return nil, store.ErrNotFound
	}
	return append([]byte(nil), d...), nil
}
func (s *Store) ListOnCallDocs(_ context.Context, kind, tenant string) ([][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := tenant + "/" + kind + "/"
	keys := []string{}
	for k := range s.oncallDocs {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	out := make([][]byte, 0, len(keys))
	for _, k := range keys {
		out = append(out, append([]byte(nil), s.oncallDocs[k]...))
	}
	return out, nil
}
func (s *Store) DeleteOnCallDoc(_ context.Context, kind, tenant, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.oncallDocs[ocKey(tenant, kind, id)]; !ok {
		return store.ErrNotFound
	}
	delete(s.oncallDocs, ocKey(tenant, kind, id))
	return nil
}
