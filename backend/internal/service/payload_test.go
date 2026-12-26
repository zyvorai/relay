// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func newPayloadSvc(t *testing.T) (*Service, *memory.Store) {
	t.Helper()
	st := memory.New()
	return New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events"), st
}

func putSchemaPolicy(t *testing.T, st *memory.Store, schema map[string]any, at time.Time) {
	t.Helper()
	p := domain.Policy{ID: "irrigation", TenantID: "acme", Name: "Irrigation", EventTypes: []string{"irrigation.required"}, Enabled: true,
		AckRequired: true, AckTimeoutSeconds: 60, InitialChannels: []string{"fcm"}, MaxAttempts: 3, PayloadSchema: schema, CreatedAt: at, UpdatedAt: at}
	if err := st.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func ev(key string, data map[string]any) domain.Event {
	return domain.Event{TenantID: "acme", Type: "irrigation.required", Severity: "high", IdempotencyKey: key, Data: data}
}

var zoneSchema = map[string]any{
	"type": "object", "required": []any{"zone"},
	"properties": map[string]any{"zone": map[string]any{"type": "string", "pattern": "^[A-Z][0-9]+$"}},
}

func TestAcceptRejectsPayloadThatViolatesThePolicySchema(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	putSchemaPolicy(t, st, zoneSchema, time.Now())

	_, created, err := s.AcceptEvent(ctx, ev("k1", map[string]any{"zone": "north"}))
	var bad *InvalidPayloadError
	if !errors.As(err, &bad) || created {
		t.Fatalf("want InvalidPayloadError, got created=%v err=%v", created, err)
	}
	if bad.PolicyID != "irrigation" || len(bad.Violations) != 1 || !strings.Contains(bad.Violations[0], "data.zone") {
		t.Fatalf("violations: %+v", bad)
	}
	if !strings.Contains(err.Error(), "irrigation") {
		t.Fatalf("error text should name the policy: %v", err)
	}
	// Rejected means not stored: nothing to lose, nothing to dedupe against.
	if evs, _ := st.ListEvents(ctx, "acme", 10); len(evs) != 0 {
		t.Fatalf("a rejected event must not be stored: %+v", evs)
	}
	// The same key can be sent again with a corrected payload.
	if _, created, err := s.AcceptEvent(ctx, ev("k1", map[string]any{"zone": "A4"})); err != nil || !created {
		t.Fatalf("corrected retry: created=%v err=%v", created, err)
	}
}

func TestAcceptWithoutASchemaOrPolicyIsUnchanged(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	// No policy at all.
	if _, _, err := s.AcceptEvent(ctx, ev("a", map[string]any{"anything": 1})); err != nil {
		t.Fatalf("no policy: %v", err)
	}
	// A policy with no schema.
	putSchemaPolicy(t, st, nil, time.Now())
	if _, _, err := s.AcceptEvent(ctx, ev("b", map[string]any{"anything": 1})); err != nil {
		t.Fatalf("policy without schema: %v", err)
	}
	// A different event type is not covered by the schema policy.
	putSchemaPolicy(t, st, zoneSchema, time.Now().Add(time.Second))
	other := domain.Event{TenantID: "acme", Type: "weather.report", IdempotencyKey: "c", Data: map[string]any{"zone": 5}}
	if _, _, err := s.AcceptEvent(ctx, other); err != nil {
		t.Fatalf("event type outside the policy: %v", err)
	}
}

func TestEditingThePolicySchemaTakesEffectImmediately(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	now := time.Now()
	putSchemaPolicy(t, st, zoneSchema, now)
	if _, _, err := s.AcceptEvent(ctx, ev("k1", map[string]any{"zone": "A1"})); err != nil {
		t.Fatal(err)
	}
	// Tighten the schema (new UpdatedAt invalidates the compiled-validator cache).
	strict := map[string]any{"type": "object", "required": []any{"zone", "moisture"}}
	putSchemaPolicy(t, st, strict, now.Add(time.Minute))
	if _, _, err := s.AcceptEvent(ctx, ev("k2", map[string]any{"zone": "A1"})); err == nil {
		t.Fatal("the tightened schema must reject an event without moisture")
	}
	// Remove it again.
	putSchemaPolicy(t, st, nil, now.Add(2*time.Minute))
	if _, _, err := s.AcceptEvent(ctx, ev("k3", map[string]any{"zone": "A1"})); err != nil {
		t.Fatalf("schema removed: %v", err)
	}
}

func TestAnUncompilableStoredSchemaFailsOpen(t *testing.T) {
	s, st := newPayloadSvc(t)
	// Bypasses the API's validation, as a corrupted or hand-edited row would.
	putSchemaPolicy(t, st, map[string]any{"$ref": "#/nowhere"}, time.Now())
	if _, created, err := s.AcceptEvent(context.Background(), ev("k", map[string]any{"x": 1})); err != nil || !created {
		t.Fatalf("a broken schema must not block ingestion: created=%v err=%v", created, err)
	}
}

func TestDuplicateAfterAcceptanceIsStillADuplicate(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	putSchemaPolicy(t, st, zoneSchema, time.Now())
	first, _, err := s.AcceptEvent(ctx, ev("same", map[string]any{"zone": "A4"}))
	if err != nil {
		t.Fatal(err)
	}
	again, created, err := s.AcceptEvent(ctx, ev("same", map[string]any{"zone": "A4"}))
	if err != nil || created || again.ID != first.ID {
		t.Fatalf("retry of a valid event: created=%v id=%s/%s err=%v", created, again.ID, first.ID, err)
	}
}
