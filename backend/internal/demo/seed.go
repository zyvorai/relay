package demo

import (
	"context"
	"fmt"
	"time"

	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/domain"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/service"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store"
)

func Seed(ctx context.Context, st store.Store, svc *service.Service, tenant string) error {
	now := time.Now().UTC()
	p := domain.Policy{
		ID: "pol_critical_farm", TenantID: tenant, Name: "Critical farm action", Description: "Push first, escalate when acknowledgement is missing, require approval for physical action and verify telemetry.",
		EventTypes: []string{"irrigation.required", "disease.risk.critical", "device.control.required"}, Severities: []string{"critical", "high"}, InitialChannels: []string{"fcm"},
		AckRequired: true, AckTimeoutSeconds: 8, Escalations: []domain.EscalationStep{{AfterSeconds: 8, Channel: "sms", Template: "critical_escalation"}, {AfterSeconds: 12, Channel: "email", Template: "operator_escalation"}},
		RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 60, MaxAttempts: 5, Enabled: true, Labels: map[string]string{"environment": "demo", "reliability": "critical"}, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.PutPolicy(ctx, p); err != nil {
		return err
	}
	p2 := domain.Policy{ID: "pol_advisory", TenantID: tenant, Name: "Advisory notification", Description: "Non-critical advisories require durable notification but no action approval.", EventTypes: []string{"crop.advisory", "weather.advisory"}, Severities: []string{"info", "medium"}, InitialChannels: []string{"fcm"}, AckRequired: false, MaxAttempts: 4, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if err := st.PutPolicy(ctx, p2); err != nil {
		return err
	}

	samples := []domain.Event{
		{Type: "irrigation.required", Source: "Karnataka / Farm 184 / Zone A4", Severity: "critical", IdempotencyKey: "demo/irrigation/184/A4", Data: map[string]any{"recipient": "demo-device-token", "fcm_recipient": "demo-device-token", "sms_recipient": "+910000000000", "email_recipient": "operator@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4", "duration_minutes": 15}}, "verification_delay_seconds": 4}},
		{Type: "crop.advisory", Source: "Nashik / Vineyard 22", Severity: "info", IdempotencyKey: "demo/advisory/vineyard22", Data: map[string]any{"recipient": "demo-device-token"}},
		{Type: "disease.risk.critical", Source: "Pune / Plot 51", Severity: "high", IdempotencyKey: "demo/disease/plot51", Data: map[string]any{"recipient": "demo-device-token", "sms_recipient": "+910000000001", "email_recipient": "agronomist@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "inspection.create", "payload": map[string]any{"plot": "51"}}, "verification_delay_seconds": 5}},
	}
	for i, e := range samples {
		e.TenantID = tenant
		e.OccurredAt = now.Add(-time.Duration((i+1)*7) * time.Minute)
		if _, _, err := svc.AcceptEvent(ctx, e); err != nil {
			return fmt.Errorf("seed event: %w", err)
		}
	}
	return nil
}

func Scenario(name, tenant string) domain.Event {
	ts := time.Now().UTC().Format("20060102T150405.000000000")
	base := domain.Event{TenantID: tenant, Severity: "critical", Source: "Demo Farm / Zone A4", IdempotencyKey: "sim/" + name + "/" + ts, Data: map[string]any{"recipient": "demo-device-token", "sms_recipient": "+910000000000", "email_recipient": "ops@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4", "duration_minutes": 15}}, "verification_delay_seconds": 3}}
	switch name {
	case "notification-failure":
		base.Type = "irrigation.required"
		base.Data["force_fcm_failure"] = true
	case "verification-failure":
		base.Type = "irrigation.required"
		base.Data["verification_fail"] = true
	case "disease-critical":
		base.Type = "disease.risk.critical"
		base.Source = "Demo Vineyard / Block 7"
		base.Data["recommended_action"] = map[string]any{"target": "farm-controller", "command": "inspection.create", "payload": map[string]any{"block": "7"}}
	default:
		base.Type = "irrigation.required"
	}
	return base
}
