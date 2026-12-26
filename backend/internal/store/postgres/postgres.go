// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build postgres

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

type Store struct{ pool *pgxpool.Pool }

func (s *Store) Health(ctx context.Context) error { return s.pool.Ping(ctx) }

func Open(ctx context.Context, url string) (store.Store, func(), error) {
	p, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, func() {}, err
	}
	if err = p.Ping(ctx); err != nil {
		p.Close()
		return nil, func() {}, err
	}
	return &Store{pool: p}, p.Close, nil
}
func js(v any) []byte              { b, _ := json.Marshal(v); return b }
func unmarshal[T any](b []byte) *T { var v T; _ = json.Unmarshal(b, &v); return &v }
func isUnique(err error) bool {
	return err != nil && (errors.Is(err, pgx.ErrNoRows) == false) && (contains(err.Error(), "duplicate key") || contains(err.Error(), "unique constraint"))
}
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func (s *Store) CreateEvent(ctx context.Context, e domain.Event, j domain.Job, a domain.AuditEntry) (bool, domain.Event, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, e, err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, `INSERT INTO relay_events(tenant_id,id,type,source,severity,state,correlation_id,idempotency_key,data,occurred_at,accepted_at,updated_at,policy_id,tags) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT(tenant_id,idempotency_key) DO NOTHING`, e.TenantID, e.ID, e.Type, e.Source, e.Severity, e.State, e.CorrelationID, e.IdempotencyKey, js(e.Data), e.OccurredAt, e.AcceptedAt, e.UpdatedAt, e.PolicyID, js(e.Tags))
	if err != nil {
		return false, e, err
	}
	if ct.RowsAffected() == 0 {
		_ = tx.Rollback(ctx)
		_ = s.IncrementDuplicate(ctx, e.TenantID)
		var id string
		if er := s.pool.QueryRow(ctx, `SELECT id FROM relay_events WHERE tenant_id=$1 AND idempotency_key=$2`, e.TenantID, e.IdempotencyKey).Scan(&id); er != nil {
			return false, e, er
		}
		out, er := s.GetEvent(ctx, e.TenantID, id)
		return false, out, er
	}
	_, err = tx.Exec(ctx, `INSERT INTO relay_jobs(tenant_id,id,event_id,kind,run_at,attempts,max_attempts,status,payload,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, j.TenantID, j.ID, j.EventID, j.Kind, j.RunAt, j.Attempts, j.Max, j.Status, js(j.Payload), j.CreatedAt, j.UpdatedAt)
	if err != nil {
		return false, e, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO relay_audit(tenant_id,event_id,at,kind,state,actor,message,details) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.TenantID, a.EventID, a.At, a.Kind, a.State, a.Actor, a.Message, js(a.Details))
	if err != nil {
		return false, e, err
	}
	outboxID := domain.NewID("obx")
	body, _ := json.Marshal(e)
	_, err = tx.Exec(ctx, `INSERT INTO relay_outbox(tenant_id,id,event_id,topic,payload,attributes,status,created_at) VALUES($1,$2,$3,$4,$5,$6,'pending',$7)`,
		e.TenantID, outboxID, e.ID, "zyvor-revati-events", body, js(map[string]string{
			"tenant": e.TenantID, "event_type": e.Type, "idempotency_key": e.IdempotencyKey,
			"correlation_id": e.CorrelationID, "event_id": e.ID,
		}), e.AcceptedAt)
	if err != nil {
		// Outbox table may be absent on older DBs; keep accept durable without failing the TX hard if migration 002 missing.
		// Prefer fail-closed when table exists but insert fails for other reasons: detect missing relation.
		if !contains(err.Error(), "relay_outbox") && !contains(err.Error(), "does not exist") {
			return false, e, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return false, e, err
	}
	return true, e, nil
}
func scanEvent(row pgx.Row) (domain.Event, error) {
	var e domain.Event
	var data, tags []byte
	err := row.Scan(&e.TenantID, &e.ID, &e.Type, &e.Source, &e.Severity, &e.State, &e.CorrelationID, &e.IdempotencyKey, &data, &e.OccurredAt, &e.AcceptedAt, &e.UpdatedAt, &e.PolicyID, &tags)
	if err != nil {
		return e, err
	}
	_ = json.Unmarshal(data, &e.Data)
	_ = json.Unmarshal(tags, &e.Tags)
	return e, nil
}

const eventCols = `tenant_id,id,type,source,severity,state,correlation_id,idempotency_key,data,occurred_at,accepted_at,updated_at,policy_id,tags`

func (s *Store) GetEvent(ctx context.Context, t, id string) (domain.Event, error) {
	e, err := scanEvent(s.pool.QueryRow(ctx, `SELECT `+eventCols+` FROM relay_events WHERE tenant_id=$1 AND id=$2`, t, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return e, store.ErrNotFound
	}
	hydrateForgeDecision(&e)
	return e, err
}
func hydrateForgeDecision(e *domain.Event) {
	if e.ForgeDecisionRecordID == "" && e.Tags != nil {
		e.ForgeDecisionRecordID = e.Tags[domain.TagForgeDecisionRecordID]
	}
}
func (s *Store) ListEvents(ctx context.Context, t string, limit int) ([]domain.Event, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+eventCols+` FROM relay_events WHERE tenant_id=$1 ORDER BY accepted_at DESC LIMIT $2`, t, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		e, er := scanEvent(rows)
		if er != nil {
			return nil, er
		}
		hydrateForgeDecision(&e)
		out = append(out, e)
	}
	return out, rows.Err()
}
func (s *Store) UpdateEventState(ctx context.Context, t, id, state string, at time.Time) error {
	// Do not let workers regress terminal failed/verified states.
	ct, err := s.pool.Exec(ctx, `
UPDATE relay_events SET state=$3, updated_at=$4
WHERE tenant_id=$1 AND id=$2
  AND NOT (state IN ('failed','verified','compensated') AND $3::text NOT IN ('failed','verified','compensated'))`, t, id, state, at)
	if err == nil && ct.RowsAffected() == 0 {
		var cur string
		qerr := s.pool.QueryRow(ctx, `SELECT state FROM relay_events WHERE tenant_id=$1 AND id=$2`, t, id).Scan(&cur)
		if qerr != nil {
			return store.ErrNotFound
		}
		if domain.IsTerminalState(cur) {
			return nil
		}
		return store.ErrNotFound
	}
	return err
}
func (s *Store) MergeEventTags(ctx context.Context, t, id string, tags map[string]string, at time.Time) error {
	e, err := s.GetEvent(ctx, t, id)
	if err != nil {
		return err
	}
	merged := map[string]string{}
	for k, v := range e.Tags {
		merged[k] = v
	}
	for k, v := range tags {
		merged[k] = v
	}
	_, err = s.pool.Exec(ctx, `UPDATE relay_events SET tags=$3, updated_at=$4 WHERE tenant_id=$1 AND id=$2`, t, id, js(merged), at)
	return err
}
func (s *Store) AppendAudit(ctx context.Context, a domain.AuditEntry) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_audit(tenant_id,event_id,at,kind,state,actor,message,details) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.TenantID, a.EventID, a.At, a.Kind, a.State, a.Actor, a.Message, js(a.Details))
	return err
}
func (s *Store) Timeline(ctx context.Context, t, e string) ([]domain.AuditEntry, error) {
	rows, err := s.pool.Query(ctx, `SELECT seq,tenant_id,event_id,at,kind,state,actor,message,details FROM relay_audit WHERE tenant_id=$1 AND event_id=$2 ORDER BY seq`, t, e)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditEntry{}
	for rows.Next() {
		var a domain.AuditEntry
		var d []byte
		if err = rows.Scan(&a.Seq, &a.TenantID, &a.EventID, &a.At, &a.Kind, &a.State, &a.Actor, &a.Message, &d); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(d, &a.Details)
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) CreateAck(ctx context.Context, a domain.Ack) (bool, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_acks(tenant_id,event_id,id,actor,decision,note,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, a.TenantID, a.EventID, a.ID, a.Actor, a.Decision, a.Note, a.CreatedAt)
	if isUnique(err) {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) HasAck(ctx context.Context, t, e string) (bool, domain.Ack, error) {
	var a domain.Ack
	err := s.pool.QueryRow(ctx, `SELECT id,tenant_id,event_id,actor,decision,note,created_at FROM relay_acks WHERE tenant_id=$1 AND event_id=$2`, t, e).Scan(&a.ID, &a.TenantID, &a.EventID, &a.Actor, &a.Decision, &a.Note, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, a, nil
	}
	return err == nil, a, err
}
func (s *Store) AddApproval(ctx context.Context, a domain.Approval) (bool, error) {
	tag, err := s.pool.Exec(ctx, `INSERT INTO relay_approvals(tenant_id,event_id,actor,note,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, a.TenantID, a.EventID, a.Actor, a.Note, a.CreatedAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
func (s *Store) ListApprovals(ctx context.Context, t, e string) ([]domain.Approval, error) {
	rows, err := s.pool.Query(ctx, `SELECT tenant_id,event_id,actor,note,created_at FROM relay_approvals WHERE tenant_id=$1 AND event_id=$2 ORDER BY created_at, actor`, t, e)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Approval{}
	for rows.Next() {
		var a domain.Approval
		if err := rows.Scan(&a.TenantID, &a.EventID, &a.Actor, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) CreateNotification(ctx context.Context, n domain.NotificationAttempt) (bool, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_notifications(tenant_id,id,event_id,channel,recipient,template,variables,idempotency_key,attempt,state,provider,provider_id,error,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`, n.TenantID, n.ID, n.EventID, n.Channel, n.Recipient, n.Template, js(n.Variables), n.IdempotencyKey, n.Attempt, n.State, n.Provider, n.ProviderID, n.Error, n.CreatedAt, n.UpdatedAt)
	if isUnique(err) {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) UpdateNotification(ctx context.Context, t, id, state, providerID, errMsg string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_notifications SET state=$3,provider_id=$4,error=$5,updated_at=$6 WHERE tenant_id=$1 AND id=$2`, t, id, state, providerID, errMsg, at)
	return err
}
func (s *Store) ListNotifications(ctx context.Context, t, e string) ([]domain.NotificationAttempt, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,event_id,channel,recipient,template,variables,idempotency_key,attempt,state,provider,provider_id,error,created_at,updated_at FROM relay_notifications WHERE tenant_id=$1 AND event_id=$2 ORDER BY created_at`, t, e)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.NotificationAttempt{}
	for rows.Next() {
		var n domain.NotificationAttempt
		var vars []byte
		if err = rows.Scan(&n.ID, &n.TenantID, &n.EventID, &n.Channel, &n.Recipient, &n.Template, &vars, &n.IdempotencyKey, &n.Attempt, &n.State, &n.Provider, &n.ProviderID, &n.Error, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(vars, &n.Variables)
		out = append(out, n)
	}
	return out, rows.Err()
}
func scanAction(row pgx.Row) (domain.ActionIntent, error) {
	var a domain.ActionIntent
	var payload []byte
	err := row.Scan(&a.ID, &a.TenantID, &a.EventID, &a.Target, &a.Command, &a.IdempotencyKey, &payload, &a.State, &a.ProviderID, &a.Error, &a.Kind, &a.CompensatesActionID, &a.CreatedAt, &a.UpdatedAt)
	_ = json.Unmarshal(payload, &a.Payload)
	return a, err
}
func (s *Store) CreateAction(ctx context.Context, a domain.ActionIntent) (bool, domain.ActionIntent, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_actions(tenant_id,id,event_id,target,command,idempotency_key,payload,state,provider_id,error,kind,compensates_action_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, a.TenantID, a.ID, a.EventID, a.Target, a.Command, a.IdempotencyKey, js(a.Payload), a.State, a.ProviderID, a.Error, a.Kind, a.CompensatesActionID, a.CreatedAt, a.UpdatedAt)
	if isUnique(err) {
		x, er := scanAction(s.pool.QueryRow(ctx, `SELECT id,tenant_id,event_id,target,command,idempotency_key,payload,state,provider_id,error,kind,compensates_action_id,created_at,updated_at FROM relay_actions WHERE tenant_id=$1 AND idempotency_key=$2`, a.TenantID, a.IdempotencyKey))
		return false, x, er
	}
	return err == nil, a, err
}
func (s *Store) UpdateAction(ctx context.Context, a domain.ActionIntent) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_actions SET state=$3,provider_id=$4,error=$5,payload=$6,updated_at=$7 WHERE tenant_id=$1 AND id=$2`, a.TenantID, a.ID, a.State, a.ProviderID, a.Error, js(a.Payload), a.UpdatedAt)
	return err
}
func (s *Store) GetAction(ctx context.Context, t, id string) (domain.ActionIntent, error) {
	a, err := scanAction(s.pool.QueryRow(ctx, `SELECT id,tenant_id,event_id,target,command,idempotency_key,payload,state,provider_id,error,kind,compensates_action_id,created_at,updated_at FROM relay_actions WHERE tenant_id=$1 AND id=$2`, t, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, store.ErrNotFound
	}
	return a, err
}
func (s *Store) ListActions(ctx context.Context, t string, limit int) ([]domain.ActionIntent, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,event_id,target,command,idempotency_key,payload,state,provider_id,error,kind,compensates_action_id,created_at,updated_at FROM relay_actions WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2`, t, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ActionIntent{}
	for rows.Next() {
		a, er := scanAction(rows)
		if er != nil {
			return nil, er
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) CreateVerification(ctx context.Context, v domain.Verification) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_verifications(tenant_id,id,event_id,action_id,verifier,state,evidence,observed_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, v.TenantID, v.ID, v.EventID, v.ActionID, v.Verifier, v.State, js(v.Evidence), v.ObservedAt)
	return err
}
func (s *Store) ListVerifications(ctx context.Context, t, e string) ([]domain.Verification, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,event_id,action_id,verifier,state,evidence,observed_at FROM relay_verifications WHERE tenant_id=$1 AND event_id=$2 ORDER BY observed_at`, t, e)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Verification{}
	for rows.Next() {
		var v domain.Verification
		var ev []byte
		if err = rows.Scan(&v.ID, &v.TenantID, &v.EventID, &v.ActionID, &v.Verifier, &v.State, &ev, &v.ObservedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(ev, &v.Evidence)
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) PutPolicy(ctx context.Context, p domain.Policy) error {
	backend := domain.NormalizeDecisionBackend(p.DecisionBackend)
	var schema, comp []byte // NULL when absent
	if len(p.PayloadSchema) > 0 {
		schema = js(p.PayloadSchema)
	}
	if p.Compensation != nil {
		comp = js(p.Compensation)
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_policies(tenant_id,id,name,description,event_types,severities,initial_channels,ack_required,ack_timeout_seconds,escalations,require_approval,verify_action,verification_ttl_seconds,max_attempts,enabled,labels,created_at,updated_at,decision_backend,payload_schema,compensation,verify_deadline_seconds,approval,initial_targets,group_by,group_window_seconds) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26) ON CONFLICT(tenant_id,id) DO UPDATE SET name=excluded.name,description=excluded.description,event_types=excluded.event_types,severities=excluded.severities,initial_channels=excluded.initial_channels,ack_required=excluded.ack_required,ack_timeout_seconds=excluded.ack_timeout_seconds,escalations=excluded.escalations,require_approval=excluded.require_approval,verify_action=excluded.verify_action,verification_ttl_seconds=excluded.verification_ttl_seconds,max_attempts=excluded.max_attempts,enabled=excluded.enabled,labels=excluded.labels,updated_at=excluded.updated_at,decision_backend=excluded.decision_backend,payload_schema=excluded.payload_schema,compensation=excluded.compensation,verify_deadline_seconds=excluded.verify_deadline_seconds,approval=excluded.approval,initial_targets=excluded.initial_targets,group_by=excluded.group_by,group_window_seconds=excluded.group_window_seconds`, p.TenantID, p.ID, p.Name, p.Description, js(p.EventTypes), js(p.Severities), js(p.InitialChannels), p.AckRequired, p.AckTimeoutSeconds, js(p.Escalations), p.RequireApproval, p.VerifyAction, p.VerificationTTLSeconds, p.MaxAttempts, p.Enabled, js(p.Labels), p.CreatedAt, p.UpdatedAt, backend, schema, comp, p.VerifyDeadlineSeconds, p.Approval, js(p.InitialTargets), js(p.GroupBy), p.GroupWindowSeconds)
	return err
}
func scanPolicy(row pgx.Row) (domain.Policy, error) {
	var p domain.Policy
	var ets, sevs, chs, esc, labels, schema, comp, targets, groupBy []byte
	var backend string
	err := row.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &ets, &sevs, &chs, &p.AckRequired, &p.AckTimeoutSeconds, &esc, &p.RequireApproval, &p.VerifyAction, &p.VerificationTTLSeconds, &p.MaxAttempts, &p.Enabled, &labels, &p.CreatedAt, &p.UpdatedAt, &backend, &schema, &comp, &p.VerifyDeadlineSeconds, &p.Approval, &targets, &groupBy, &p.GroupWindowSeconds)
	_ = json.Unmarshal(ets, &p.EventTypes)
	_ = json.Unmarshal(sevs, &p.Severities)
	_ = json.Unmarshal(chs, &p.InitialChannels)
	_ = json.Unmarshal(esc, &p.Escalations)
	_ = json.Unmarshal(targets, &p.InitialTargets)
	_ = json.Unmarshal(groupBy, &p.GroupBy)
	_ = json.Unmarshal(labels, &p.Labels)
	if len(schema) > 0 {
		_ = json.Unmarshal(schema, &p.PayloadSchema)
	}
	if len(comp) > 0 {
		p.Compensation = unmarshal[domain.Compensation](comp)
	}
	p.DecisionBackend = domain.NormalizeDecisionBackend(backend)
	return p, err
}
func (s *Store) ListPolicies(ctx context.Context, t string) ([]domain.Policy, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,name,description,event_types,severities,initial_channels,ack_required,ack_timeout_seconds,escalations,require_approval,verify_action,verification_ttl_seconds,max_attempts,enabled,labels,created_at,updated_at,COALESCE(decision_backend,'native'),payload_schema,compensation,verify_deadline_seconds,approval,initial_targets,group_by,group_window_seconds FROM relay_policies WHERE tenant_id=$1 ORDER BY name`, t)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Policy{}
	for rows.Next() {
		p, er := scanPolicy(rows)
		if er != nil {
			return nil, er
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func strMatch(xs []string, v string) bool {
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
func (s *Store) MatchPolicy(ctx context.Context, t, eventType, severity string) (domain.Policy, error) {
	ps, err := s.ListPolicies(ctx, t)
	if err != nil {
		return domain.Policy{}, err
	}
	for _, p := range ps {
		if p.Enabled && strMatch(p.EventTypes, eventType) && strMatch(p.Severities, severity) {
			return p, nil
		}
	}
	return domain.Policy{}, store.ErrNotFound
}
func (s *Store) DeletePolicy(ctx context.Context, t, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM relay_policies WHERE tenant_id=$1 AND id=$2`, t, id)
	return err
}
func (s *Store) PutCategory(ctx context.Context, c domain.Category) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_categories(tenant_id,id,name,description,icon,tone,policy_template,action_target_key,action_target_url_placeholder,relay_edge_family,builtin,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(tenant_id,id) DO UPDATE SET name=excluded.name,description=excluded.description,icon=excluded.icon,tone=excluded.tone,policy_template=excluded.policy_template,action_target_key=excluded.action_target_key,action_target_url_placeholder=excluded.action_target_url_placeholder,relay_edge_family=excluded.relay_edge_family,builtin=excluded.builtin,updated_at=excluded.updated_at`, c.TenantID, c.ID, c.Name, c.Description, c.Icon, c.Tone, js(c.PolicyTemplate), c.ActionTargetKey, c.ActionTargetURLPlaceholder, c.RevatiEdgeFamily, c.Builtin, c.CreatedAt, c.UpdatedAt)
	return err
}
func scanCategory(row pgx.Row) (domain.Category, error) {
	var c domain.Category
	var tmpl []byte
	err := row.Scan(&c.ID, &c.TenantID, &c.Name, &c.Description, &c.Icon, &c.Tone, &tmpl, &c.ActionTargetKey, &c.ActionTargetURLPlaceholder, &c.RevatiEdgeFamily, &c.Builtin, &c.CreatedAt, &c.UpdatedAt)
	_ = json.Unmarshal(tmpl, &c.PolicyTemplate)
	return c, err
}
func (s *Store) ListCategories(ctx context.Context, t string) ([]domain.Category, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,name,description,icon,tone,policy_template,action_target_key,action_target_url_placeholder,relay_edge_family,builtin,created_at,updated_at FROM relay_categories WHERE tenant_id=$1 ORDER BY name`, t)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Category{}
	for rows.Next() {
		c, er := scanCategory(rows)
		if er != nil {
			return nil, er
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (s *Store) GetCategory(ctx context.Context, t, id string) (domain.Category, error) {
	row := s.pool.QueryRow(ctx, `SELECT id,tenant_id,name,description,icon,tone,policy_template,action_target_key,action_target_url_placeholder,relay_edge_family,builtin,created_at,updated_at FROM relay_categories WHERE tenant_id=$1 AND id=$2`, t, id)
	c, err := scanCategory(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, store.ErrNotFound
	}
	return c, err
}
func (s *Store) DeleteCategory(ctx context.Context, t, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM relay_categories WHERE tenant_id=$1 AND id=$2`, t, id)
	return err
}
func (s *Store) PutTenant(ctx context.Context, t domain.Tenant) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_tenants(id,name,description,status,builtin,template_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(id) DO UPDATE SET name=excluded.name,description=excluded.description,status=excluded.status,builtin=excluded.builtin,template_id=excluded.template_id,updated_at=excluded.updated_at`, t.ID, t.Name, t.Description, t.Status, t.Builtin, t.TemplateID, t.CreatedAt, t.UpdatedAt)
	return err
}
func scanTenant(row pgx.Row) (domain.Tenant, error) {
	var t domain.Tenant
	err := row.Scan(&t.ID, &t.Name, &t.Description, &t.Status, &t.Builtin, &t.TemplateID, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}
func (s *Store) ListTenants(ctx context.Context) ([]domain.Tenant, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,name,description,status,builtin,template_id,created_at,updated_at FROM relay_tenants ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Tenant{}
	for rows.Next() {
		t, er := scanTenant(rows)
		if er != nil {
			return nil, er
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) GetTenant(ctx context.Context, id string) (domain.Tenant, error) {
	row := s.pool.QueryRow(ctx, `SELECT id,name,description,status,builtin,template_id,created_at,updated_at FROM relay_tenants WHERE id=$1`, id)
	t, err := scanTenant(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Tenant{}, store.ErrNotFound
	}
	return t, err
}

// purgeTenantDataTx deletes every data row for tenant across all 14
// tenant-scoped tables, within the caller's transaction. Order doesn't
// matter — none of these tables declare foreign keys to each other.
// relay_admin_audit is deliberately excluded: the record that a tenant WAS
// purged/deleted must survive the purge itself.
func purgeTenantDataTx(ctx context.Context, tx pgx.Tx, tenant string) error {
	tables := []string{
		"relay_events", "relay_audit", "relay_acks", "relay_notifications",
		"relay_actions", "relay_verifications", "relay_policies", "relay_jobs",
		"relay_counters", "relay_outbox", "relay_inbox", "relay_scenarios",
		"relay_settings", "relay_categories", "relay_api_keys", "relay_approvals",
		"relay_webhooks", "relay_webhook_deliveries", "relay_oncall",
	}
	for _, tbl := range tables {
		if _, err := tx.Exec(ctx, `DELETE FROM `+tbl+` WHERE tenant_id=$1`, tenant); err != nil {
			return fmt.Errorf("purge %s: %w", tbl, err)
		}
	}
	return nil
}
func (s *Store) PurgeTenantData(ctx context.Context, tenant string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := purgeTenantDataTx(ctx, tx, tenant); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) DeleteTenant(ctx context.Context, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := purgeTenantDataTx(ctx, tx, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM relay_tenants WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DeleteEventsByType deletes every event of the given types for tenant,
// plus every row referencing those events, within one transaction. See
// store.Store.DeleteEventsByType.
func (s *Store) DeleteEventsByType(ctx context.Context, tenant string, types []string) (int, error) {
	if len(types) == 0 {
		return 0, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT id FROM relay_events WHERE tenant_id=$1 AND type=ANY($2)`, tenant, types)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, tx.Commit(ctx)
	}

	if err := deleteEventIDsTx(ctx, tx, tenant, ids); err != nil {
		return 0, err
	}
	return len(ids), tx.Commit(ctx)
}

// deleteEventIDsTx removes the given events of tenant plus every row that
// references them, inside tx.
func deleteEventIDsTx(ctx context.Context, tx pgx.Tx, tenant string, ids []string) error {
	refTables := []string{"relay_jobs", "relay_outbox", "relay_audit", "relay_acks", "relay_approvals", "relay_notifications", "relay_actions", "relay_verifications"}
	for _, tbl := range refTables {
		if _, err := tx.Exec(ctx, `DELETE FROM `+tbl+` WHERE tenant_id=$1 AND event_id=ANY($2)`, tenant, ids); err != nil {
			return fmt.Errorf("purge %s: %w", tbl, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM relay_events WHERE tenant_id=$1 AND id=ANY($2)`, tenant, ids); err != nil {
		return fmt.Errorf("purge relay_events: %w", err)
	}
	return nil
}

func (s *Store) DeleteFinishedEventsBefore(ctx context.Context, cutoff time.Time, states []string, limit int) (int, error) {
	if len(states) == 0 {
		return 0, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT tenant_id, id FROM relay_events WHERE state=ANY($1) AND updated_at < $2 ORDER BY updated_at ASC LIMIT $3`, states, cutoff, limit)
	if err != nil {
		return 0, err
	}
	byTenant := map[string][]string{}
	n := 0
	for rows.Next() {
		var t, id string
		if err := rows.Scan(&t, &id); err != nil {
			rows.Close()
			return 0, err
		}
		byTenant[t] = append(byTenant[t], id)
		n++
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for t, ids := range byTenant {
		if err := deleteEventIDsTx(ctx, tx, t, ids); err != nil {
			return 0, err
		}
	}
	return n, tx.Commit(ctx)
}

func (s *Store) ListEventsFiltered(ctx context.Context, t string, f store.EventFilter, limit int) ([]domain.Event, error) {
	q := `SELECT ` + eventCols + ` FROM relay_events WHERE tenant_id=$1`
	args := []any{t}
	add := func(cond string, v any) {
		args = append(args, v)
		q += fmt.Sprintf(" AND "+cond, len(args))
	}
	if !f.From.IsZero() {
		add("accepted_at >= $%d", f.From)
	}
	if !f.To.IsZero() {
		add("accepted_at < $%d", f.To)
	}
	if f.Type != "" {
		add("type = $%d", f.Type)
	}
	if f.Severity != "" {
		add("severity = $%d", f.Severity)
	}
	if f.State != "" {
		add("state = $%d", f.State)
	}
	args = append(args, limit)
	q += fmt.Sprintf(" ORDER BY accepted_at DESC LIMIT $%d", len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		e, er := scanEvent(rows)
		if er != nil {
			return nil, er
		}
		hydrateForgeDecision(&e)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) AppendAdminAudit(ctx context.Context, a domain.AdminAuditEntry) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_admin_audit(tenant_id,actor,action,target,at,details) VALUES($1,$2,$3,$4,$5,$6)`, a.TenantID, a.Actor, a.Action, a.Target, a.At, js(a.Details))
	return err
}
func (s *Store) ListAdminAudit(ctx context.Context, tenant string, limit int) ([]domain.AdminAuditEntry, error) {
	var rows pgx.Rows
	var err error
	if tenant == "" {
		rows, err = s.pool.Query(ctx, `SELECT seq,tenant_id,actor,action,target,at,details FROM relay_admin_audit ORDER BY seq DESC LIMIT $1`, limit)
	} else {
		rows, err = s.pool.Query(ctx, `SELECT seq,tenant_id,actor,action,target,at,details FROM relay_admin_audit WHERE tenant_id=$1 ORDER BY seq DESC LIMIT $2`, tenant, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AdminAuditEntry{}
	for rows.Next() {
		var a domain.AdminAuditEntry
		var d []byte
		if err := rows.Scan(&a.Seq, &a.TenantID, &a.Actor, &a.Action, &a.Target, &a.At, &d); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(d, &a.Details)
		out = append(out, a)
	}
	return out, rows.Err()
}

// RevokeToken also opportunistically deletes already-expired rows on every
// call — cheap, avoids needing a separate cleanup cron for what's a
// low-write-volume table (one row per logout, not per request).
func (s *Store) RevokeToken(ctx context.Context, jti string, expiresAt time.Time) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM relay_revoked_tokens WHERE expires_at < now()`); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_revoked_tokens(jti,expires_at) VALUES($1,$2) ON CONFLICT(jti) DO UPDATE SET expires_at=excluded.expires_at`, jti, expiresAt)
	return err
}
func (s *Store) CreateAPIKey(ctx context.Context, k domain.APIKey) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_api_keys(id,tenant_id,name,role,secret_hash,created_by,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		k.ID, k.TenantID, k.Name, k.Role, k.SecretHash, k.CreatedBy, k.CreatedAt, k.ExpiresAt)
	if isUnique(err) {
		return store.ErrConflict
	}
	return err
}

const apiKeyCols = `id,tenant_id,name,role,secret_hash,created_by,created_at,last_used_at,expires_at,revoked_at`

func scanAPIKey(row pgx.Row) (domain.APIKey, error) {
	var k domain.APIKey
	err := row.Scan(&k.ID, &k.TenantID, &k.Name, &k.Role, &k.SecretHash, &k.CreatedBy, &k.CreatedAt, &k.LastUsedAt, &k.ExpiresAt, &k.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return k, store.ErrNotFound
	}
	return k, err
}
func (s *Store) GetAPIKey(ctx context.Context, id string) (domain.APIKey, error) {
	return scanAPIKey(s.pool.QueryRow(ctx, `SELECT `+apiKeyCols+` FROM relay_api_keys WHERE id=$1`, id))
}
func (s *Store) ListAPIKeys(ctx context.Context, tenant string) ([]domain.APIKey, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+apiKeyCols+` FROM relay_api_keys WHERE tenant_id=$1 ORDER BY created_at DESC`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.APIKey{}
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
func (s *Store) RevokeAPIKey(ctx context.Context, tenant, id string, at time.Time) error {
	tag, err := s.pool.Exec(ctx, `UPDATE relay_api_keys SET revoked_at=COALESCE(revoked_at,$3) WHERE id=$1 AND tenant_id=$2`, id, tenant, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
func (s *Store) TouchAPIKey(ctx context.Context, id string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_api_keys SET last_used_at=$2 WHERE id=$1`, id, at)
	return err
}
func (s *Store) IsTokenRevoked(ctx context.Context, jti string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM relay_revoked_tokens WHERE jti=$1 AND expires_at >= now())`, jti).Scan(&exists)
	return exists, err
}

func (s *Store) PutScenario(ctx context.Context, sc domain.Scenario) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_scenarios(tenant_id,id,label,description,tag,type,severity,source,sample_data,policy_id,enabled,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(tenant_id,id) DO UPDATE SET label=excluded.label,description=excluded.description,tag=excluded.tag,type=excluded.type,severity=excluded.severity,source=excluded.source,sample_data=excluded.sample_data,policy_id=excluded.policy_id,enabled=excluded.enabled,updated_at=excluded.updated_at`, sc.TenantID, sc.ID, sc.Label, sc.Description, sc.Tag, sc.Type, sc.Severity, sc.Source, js(sc.SampleData), sc.PolicyID, sc.Enabled, sc.CreatedAt, sc.UpdatedAt)
	return err
}
func scanScenario(row pgx.Row) (domain.Scenario, error) {
	var sc domain.Scenario
	var sample []byte
	err := row.Scan(&sc.ID, &sc.TenantID, &sc.Label, &sc.Description, &sc.Tag, &sc.Type, &sc.Severity, &sc.Source, &sample, &sc.PolicyID, &sc.Enabled, &sc.CreatedAt, &sc.UpdatedAt)
	_ = json.Unmarshal(sample, &sc.SampleData)
	return sc, err
}
func (s *Store) ListScenarios(ctx context.Context, t string) ([]domain.Scenario, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,label,description,tag,type,severity,source,sample_data,policy_id,enabled,created_at,updated_at FROM relay_scenarios WHERE tenant_id=$1 ORDER BY label`, t)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Scenario{}
	for rows.Next() {
		sc, er := scanScenario(rows)
		if er != nil {
			return nil, er
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}
func (s *Store) GetScenario(ctx context.Context, t, id string) (domain.Scenario, error) {
	row := s.pool.QueryRow(ctx, `SELECT id,tenant_id,label,description,tag,type,severity,source,sample_data,policy_id,enabled,created_at,updated_at FROM relay_scenarios WHERE tenant_id=$1 AND id=$2`, t, id)
	sc, err := scanScenario(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Scenario{}, store.ErrNotFound
	}
	return sc, err
}
func (s *Store) DeleteScenario(ctx context.Context, t, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM relay_scenarios WHERE tenant_id=$1 AND id=$2`, t, id)
	return err
}
func (s *Store) GetTenantSettings(ctx context.Context, tenant string) (domain.TenantSettings, error) {
	var body []byte
	var updatedAt time.Time
	var updatedBy string
	err := s.pool.QueryRow(ctx, `SELECT body, updated_at, updated_by FROM relay_settings WHERE tenant_id=$1`, tenant).Scan(&body, &updatedAt, &updatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TenantSettings{}, store.ErrNotFound
	}
	if err != nil {
		return domain.TenantSettings{}, err
	}
	var st domain.TenantSettings
	_ = json.Unmarshal(body, &st)
	st.TenantID = tenant
	st.UpdatedAt = updatedAt
	st.UpdatedBy = updatedBy
	return st, nil
}
func (s *Store) PutTenantSettings(ctx context.Context, st domain.TenantSettings) error {
	body := js(st)
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_settings(tenant_id, body, updated_at, updated_by) VALUES($1,$2,$3,$4)
		ON CONFLICT(tenant_id) DO UPDATE SET body=excluded.body, updated_at=excluded.updated_at, updated_by=excluded.updated_by`,
		st.TenantID, body, st.UpdatedAt, st.UpdatedBy)
	return err
}
func (s *Store) ScheduleJob(ctx context.Context, j domain.Job) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_jobs(tenant_id,id,event_id,kind,run_at,attempts,max_attempts,status,lease_until,payload,last_error,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, j.TenantID, j.ID, j.EventID, j.Kind, j.RunAt, j.Attempts, j.Max, j.Status, nil, js(j.Payload), j.LastError, j.CreatedAt, j.UpdatedAt)
	return err
}
func (s *Store) ClaimDueJobs(ctx context.Context, now time.Time, kinds []string, limit int, lease time.Duration) ([]domain.Job, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var rows pgx.Rows
	if len(kinds) == 0 {
		rows, err = tx.Query(ctx, `SELECT tenant_id,id,event_id,kind,run_at,attempts,max_attempts,status,COALESCE(lease_until,'epoch'),payload,last_error,created_at,updated_at FROM relay_jobs WHERE status IN ('pending','retry','leased') AND run_at <= $1 AND (lease_until IS NULL OR lease_until < $1) ORDER BY run_at, id FOR UPDATE SKIP LOCKED LIMIT $2`, now, limit)
	} else {
		rows, err = tx.Query(ctx, `SELECT tenant_id,id,event_id,kind,run_at,attempts,max_attempts,status,COALESCE(lease_until,'epoch'),payload,last_error,created_at,updated_at FROM relay_jobs WHERE status IN ('pending','retry','leased') AND run_at <= $1 AND (lease_until IS NULL OR lease_until < $1) AND kind = ANY($2) ORDER BY run_at, id FOR UPDATE SKIP LOCKED LIMIT $3`, now, kinds, limit)
	}
	if err != nil {
		return nil, err
	}
	out := []domain.Job{}
	for rows.Next() {
		var j domain.Job
		var payload []byte
		if err = rows.Scan(&j.TenantID, &j.ID, &j.EventID, &j.Kind, &j.RunAt, &j.Attempts, &j.Max, &j.Status, &j.LeaseUntil, &payload, &j.LastError, &j.CreatedAt, &j.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		_ = json.Unmarshal(payload, &j.Payload)
		j.Attempts++
		j.Status = "leased"
		j.LeaseUntil = now.Add(lease)
		j.UpdatedAt = now
		out = append(out, j)
	}
	rows.Close()
	for _, j := range out {
		if _, err = tx.Exec(ctx, `UPDATE relay_jobs SET status='leased',attempts=$3,lease_until=$4,updated_at=$5 WHERE tenant_id=$1 AND id=$2`, j.TenantID, j.ID, j.Attempts, j.LeaseUntil, now); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CountPendingJobs(ctx context.Context, tenant string) (map[string]int, error) {
	var rows pgx.Rows
	var err error
	if tenant == "" {
		rows, err = s.pool.Query(ctx, `SELECT kind, COUNT(*) FROM relay_jobs WHERE status IN ('pending','retry','leased') GROUP BY kind`)
	} else {
		rows, err = s.pool.Query(ctx, `SELECT kind, COUNT(*) FROM relay_jobs WHERE tenant_id=$1 AND status IN ('pending','retry','leased') GROUP BY kind`, tenant)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			return nil, err
		}
		out[kind] = n
	}
	return out, rows.Err()
}
func (s *Store) CompleteJob(ctx context.Context, t, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_jobs SET status='done',lease_until=NULL,updated_at=now() WHERE tenant_id=$1 AND id=$2`, t, id)
	return err
}
func (s *Store) RetryJob(ctx context.Context, t, id string, runAt time.Time, errMsg string) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_jobs SET status='retry',run_at=$3,lease_until=NULL,last_error=$4,updated_at=now() WHERE tenant_id=$1 AND id=$2`, t, id, runAt, errMsg)
	return err
}
func (s *Store) DeadLetterJob(ctx context.Context, t, id, errMsg string) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_jobs SET status='dlq',lease_until=NULL,last_error=$3,updated_at=now() WHERE tenant_id=$1 AND id=$2`, t, id, errMsg)
	return err
}
func (s *Store) ListDeadLetterJobs(ctx context.Context, t string, limit int) ([]domain.Job, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `SELECT tenant_id,id,event_id,kind,run_at,attempts,max_attempts,status,COALESCE(lease_until,'epoch'),payload,last_error,created_at,updated_at FROM relay_jobs WHERE tenant_id=$1 AND status='dlq' ORDER BY updated_at DESC LIMIT $2`, t, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Job{}
	for rows.Next() {
		var j domain.Job
		var payload []byte
		if err = rows.Scan(&j.TenantID, &j.ID, &j.EventID, &j.Kind, &j.RunAt, &j.Attempts, &j.Max, &j.Status, &j.LeaseUntil, &payload, &j.LastError, &j.CreatedAt, &j.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(payload, &j.Payload)
		out = append(out, j)
	}
	return out, rows.Err()
}
func (s *Store) ReplayDeadLetterJob(ctx context.Context, t, id string, runAt time.Time) error {
	ct, err := s.pool.Exec(ctx, `UPDATE relay_jobs SET status='pending',attempts=0,run_at=$3,lease_until=NULL,last_error='',updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status IN ('dlq','resolved')`, t, id, runAt)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
func (s *Store) ResolveDeadLetterJob(ctx context.Context, t, id string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE relay_jobs SET status='resolved',lease_until=NULL,updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status='dlq'`, t, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
func (s *Store) IncrementDuplicate(ctx context.Context, t string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_counters(tenant_id,name,value) VALUES($1,'duplicate_suppressed',1) ON CONFLICT(tenant_id,name) DO UPDATE SET value=relay_counters.value+1`, t)
	return err
}
func (s *Store) Dashboard(ctx context.Context, t string) (domain.Dashboard, error) {
	var d domain.Dashboard
	_ = s.pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE state NOT IN ('verified','failed','compensated')),count(*) FILTER(WHERE state='awaiting_ack'),count(*) FILTER(WHERE state='escalated'),count(*) FILTER(WHERE state='verified') FROM relay_events WHERE tenant_id=$1`, t).Scan(&d.AcceptedEvents, &d.ActiveEvents, &d.AwaitingAck, &d.Escalated, &d.VerifiedActions)
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(value,0) FROM relay_counters WHERE tenant_id=$1 AND name='duplicate_suppressed'`, t).Scan(&d.DuplicateSuppressed)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM relay_jobs WHERE tenant_id=$1 AND status='dlq'`, t).Scan(&d.DLQ)
	var total, good int
	_ = s.pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE state IN ('accepted_by_provider','delivered')) FROM relay_notifications WHERE tenant_id=$1`, t).Scan(&total, &good)
	if total > 0 {
		d.NotificationSuccess = float64(good) * 100 / float64(total)
	} else {
		d.NotificationSuccess = 100
	}
	var evs, acks int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM relay_events WHERE tenant_id=$1`, t).Scan(&evs)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM relay_acks WHERE tenant_id=$1`, t).Scan(&acks)
	if evs > 0 {
		d.AckRate = float64(acks) * 100 / float64(evs)
	}
	recent, err := s.ListEvents(ctx, t, 8)
	if err == nil {
		d.RecentEvents = recent
	}
	sort.Slice(d.RecentEvents, func(i, j int) bool { return d.RecentEvents[i].AcceptedAt.After(d.RecentEvents[j].AcceptedAt) })
	return d, nil
}

func (s *Store) EnqueueOutbox(ctx context.Context, o domain.OutboxMessage) error {
	if o.Status == "" {
		o.Status = "pending"
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_outbox(tenant_id,id,event_id,topic,payload,attributes,status,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		o.TenantID, o.ID, o.EventID, o.Topic, o.Payload, js(o.Attributes), o.Status, o.CreatedAt)
	return err
}
func (s *Store) ClaimOutbox(ctx context.Context, now time.Time, limit int) ([]domain.OutboxMessage, error) {
	out, err := s.claimOutbox(ctx, now, limit, true)
	if err != nil && (contains(err.Error(), "attempts") || contains(err.Error(), "next_attempt_at") || contains(err.Error(), "last_error")) {
		return s.claimOutbox(ctx, now, limit, false)
	}
	return out, err
}
func (s *Store) claimOutbox(ctx context.Context, now time.Time, limit int, withRetryCols bool) ([]domain.OutboxMessage, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var rows pgx.Rows
	if withRetryCols {
		rows, err = tx.Query(ctx, `SELECT tenant_id,id,event_id,topic,payload,attributes,status,COALESCE(attempts,0),next_attempt_at,COALESCE(last_error,''),created_at,published_at FROM relay_outbox WHERE status='pending' AND (next_attempt_at IS NULL OR next_attempt_at <= $1) ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT $2`, now, limit)
	} else {
		rows, err = tx.Query(ctx, `SELECT tenant_id,id,event_id,topic,payload,attributes,status,created_at,published_at FROM relay_outbox WHERE status='pending' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT $1`, limit)
	}
	if err != nil {
		return nil, err
	}
	out := []domain.OutboxMessage{}
	ids := []struct{ tenant, id string }{}
	for rows.Next() {
		var o domain.OutboxMessage
		var attrs []byte
		var published *time.Time
		if withRetryCols {
			var next *time.Time
			if err := rows.Scan(&o.TenantID, &o.ID, &o.EventID, &o.Topic, &o.Payload, &attrs, &o.Status, &o.Attempts, &next, &o.LastError, &o.CreatedAt, &published); err != nil {
				rows.Close()
				return nil, err
			}
			o.NextAttemptAt = next
		} else {
			if err := rows.Scan(&o.TenantID, &o.ID, &o.EventID, &o.Topic, &o.Payload, &attrs, &o.Status, &o.CreatedAt, &published); err != nil {
				rows.Close()
				return nil, err
			}
		}
		_ = json.Unmarshal(attrs, &o.Attributes)
		o.PublishedAt = published
		o.Status = "claiming"
		out = append(out, o)
		ids = append(ids, struct{ tenant, id string }{o.TenantID, o.ID})
	}
	rows.Close()
	for _, x := range ids {
		if _, err := tx.Exec(ctx, `UPDATE relay_outbox SET status='claiming' WHERE tenant_id=$1 AND id=$2`, x.tenant, x.id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}
func (s *Store) MarkOutboxPublished(ctx context.Context, tenant, id string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_outbox SET status='published', published_at=$3 WHERE tenant_id=$1 AND id=$2`, tenant, id, at)
	return err
}
func (s *Store) RetryOutbox(ctx context.Context, tenant, id string, attempts int, runAt time.Time, errMsg string) error {
	_, err := s.pool.Exec(ctx, `UPDATE relay_outbox SET status='pending', attempts=$3, next_attempt_at=$4, last_error=$5 WHERE tenant_id=$1 AND id=$2`, tenant, id, attempts, runAt, errMsg)
	if err != nil && (contains(err.Error(), "attempts") || contains(err.Error(), "next_attempt_at")) {
		_, err = s.pool.Exec(ctx, `UPDATE relay_outbox SET status='pending' WHERE tenant_id=$1 AND id=$2`, tenant, id)
	}
	return err
}
func (s *Store) CountPendingOutbox(ctx context.Context, tenant string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM relay_outbox WHERE tenant_id=$1 AND status='pending'`, tenant).Scan(&n)
	return n, err
}
func (s *Store) ClaimInbox(ctx context.Context, tenant, consumer, messageKey, eventID string, at time.Time) (bool, error) {
	ct, err := s.pool.Exec(ctx, `INSERT INTO relay_inbox(tenant_id,consumer,message_key,event_id,received_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, tenant, consumer, messageKey, eventID, at)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

var _ = fmt.Sprintf

const webhookCols = `id,tenant_id,name,url,secret,events,enabled,created_by,created_at,updated_at`

func scanWebhook(row pgx.Row) (domain.Webhook, error) {
	var w domain.Webhook
	err := row.Scan(&w.ID, &w.TenantID, &w.Name, &w.URL, &w.Secret, &w.Events, &w.Enabled, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return w, store.ErrNotFound
	}
	return w, err
}
func (s *Store) PutWebhook(ctx context.Context, w domain.Webhook) error {
	if w.Events == nil {
		w.Events = []string{}
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_webhooks(`+webhookCols+`) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT(tenant_id,id) DO UPDATE SET name=excluded.name,url=excluded.url,secret=excluded.secret,events=excluded.events,enabled=excluded.enabled,updated_at=excluded.updated_at`,
		w.ID, w.TenantID, w.Name, w.URL, w.Secret, w.Events, w.Enabled, w.CreatedBy, w.CreatedAt, w.UpdatedAt)
	return err
}
func (s *Store) GetWebhook(ctx context.Context, tenant, id string) (domain.Webhook, error) {
	return scanWebhook(s.pool.QueryRow(ctx, `SELECT `+webhookCols+` FROM relay_webhooks WHERE tenant_id=$1 AND id=$2`, tenant, id))
}
func (s *Store) ListWebhooks(ctx context.Context, tenant string) ([]domain.Webhook, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+webhookCols+` FROM relay_webhooks WHERE tenant_id=$1 ORDER BY created_at DESC`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Webhook{}
	for rows.Next() {
		w, err := scanWebhook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
func (s *Store) DeleteWebhook(ctx context.Context, tenant, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM relay_webhooks WHERE tenant_id=$1 AND id=$2`, tenant, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM relay_webhook_deliveries WHERE tenant_id=$1 AND webhook_id=$2`, tenant, id)
	return err
}
func (s *Store) PutWebhookDelivery(ctx context.Context, d domain.WebhookDelivery) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_webhook_deliveries(id,tenant_id,webhook_id,event_id,topic,status,attempts,http_status,response,last_error,created_at,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT(tenant_id,id) DO UPDATE SET status=excluded.status,attempts=excluded.attempts,http_status=excluded.http_status,response=excluded.response,last_error=excluded.last_error,updated_at=excluded.updated_at`,
		d.ID, d.TenantID, d.WebhookID, d.EventID, d.Topic, d.Status, d.Attempts, d.HTTPStatus, d.Response, d.LastError, d.CreatedAt, d.UpdatedAt)
	return err
}
func (s *Store) ListWebhookDeliveries(ctx context.Context, tenant, webhookID string, limit int) ([]domain.WebhookDelivery, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `SELECT id,tenant_id,webhook_id,event_id,topic,status,attempts,http_status,response,last_error,created_at,updated_at
		FROM relay_webhook_deliveries WHERE tenant_id=$1 AND ($2='' OR webhook_id=$2) ORDER BY created_at DESC LIMIT $3`, tenant, webhookID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.WebhookDelivery{}
	for rows.Next() {
		var d domain.WebhookDelivery
		if err := rows.Scan(&d.ID, &d.TenantID, &d.WebhookID, &d.EventID, &d.Topic, &d.Status, &d.Attempts, &d.HTTPStatus, &d.Response, &d.LastError, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) PutOnCallDoc(ctx context.Context, kind, tenant, id string, doc []byte) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO relay_oncall(tenant_id,kind,id,doc,updated_at) VALUES($1,$2,$3,$4::jsonb,now())
		ON CONFLICT(tenant_id,kind,id) DO UPDATE SET doc=excluded.doc, updated_at=now()`, tenant, kind, id, string(doc))
	return err
}
func (s *Store) GetOnCallDoc(ctx context.Context, kind, tenant, id string) ([]byte, error) {
	var doc []byte
	err := s.pool.QueryRow(ctx, `SELECT doc FROM relay_oncall WHERE tenant_id=$1 AND kind=$2 AND id=$3`, tenant, kind, id).Scan(&doc)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, store.ErrNotFound
	}
	return doc, err
}
func (s *Store) ListOnCallDocs(ctx context.Context, kind, tenant string) ([][]byte, error) {
	rows, err := s.pool.Query(ctx, `SELECT doc FROM relay_oncall WHERE tenant_id=$1 AND kind=$2 ORDER BY id`, tenant, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := [][]byte{}
	for rows.Next() {
		var d []byte
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (s *Store) DeleteOnCallDoc(ctx context.Context, kind, tenant, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM relay_oncall WHERE tenant_id=$1 AND kind=$2 AND id=$3`, tenant, kind, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}
