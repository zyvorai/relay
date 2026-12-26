// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package demo

import (
	"context"
	"fmt"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// ScenarioNames is the simulate/{scenario} catalog for Fasal / farm PoVs.
func ScenarioNames() []string {
	return []string{
		"irrigation-critical",
		"disease-critical",
		"fertigation-critical",
		"soil-moisture-critical",
		"pump-control",
		"spray-advisory",
		"frost-alert",
		"crop-advisory",
		"weather-advisory",
		"notification-failure",
		"verification-failure",
	}
}

// FasalPolicies returns the two default Reliability-style policies used for fasal.co PoVs.
func FasalPolicies(tenant string, now time.Time) (critical, advisory domain.Policy) {
	critical = domain.Policy{
		ID: "pol_critical_farm", TenantID: tenant, Name: "Critical farm action",
		Description: "Push first, escalate when acknowledgement is missing, require approval for physical action and verify telemetry. Covers FasalJet irrigation/fertigation, disease risk, soil moisture, and pump/device control.",
		EventTypes: []string{
			"irrigation.required",
			"disease.risk.critical",
			"fertigation.required",
			"soil.moisture.critical",
			"device.control.required",
		},
		Severities: []string{"critical", "high"}, InitialChannels: []string{"fcm"},
		AckRequired: true, AckTimeoutSeconds: 8,
		Escalations: []domain.EscalationStep{
			{AfterSeconds: 8, Channel: "sms", Template: "critical_escalation"},
			{AfterSeconds: 12, Channel: "email", Template: "operator_escalation"},
		},
		RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 60, MaxAttempts: 5, Enabled: true,
		Labels: map[string]string{"environment": "demo", "reliability": "critical", "customer": "fasal"}, CreatedAt: now, UpdatedAt: now,
	}
	advisory = domain.Policy{
		ID: "pol_advisory", TenantID: tenant, Name: "Advisory notification",
		Description: "Non-critical Fasal advisories (crop, weather, spray, frost, pest) — durable notify without action approval.",
		EventTypes: []string{
			"crop.advisory",
			"weather.advisory",
			"spray.advisory",
			"frost.alert",
			"pest.advisory",
		},
		Severities: []string{"info", "medium", "high"}, InitialChannels: []string{"fcm"},
		AckRequired: false, MaxAttempts: 4, Enabled: true,
		Labels: map[string]string{"environment": "demo", "customer": "fasal"}, CreatedAt: now, UpdatedAt: now,
	}
	return critical, advisory
}

func Seed(ctx context.Context, st store.Store, svc *service.Service, tenant string) error {
	now := time.Now().UTC()
	critical, advisory := FasalPolicies(tenant, now)
	if err := st.PutPolicy(ctx, critical); err != nil {
		return err
	}
	if err := st.PutPolicy(ctx, advisory); err != nil {
		return err
	}
	if err := SeedScenarios(ctx, st, tenant, now); err != nil {
		return err
	}

	samples := []domain.Event{
		{Type: "irrigation.required", Source: "Karnataka / Farm 184 / Zone A4", Severity: "critical", IdempotencyKey: "demo/irrigation/184/A4", Data: map[string]any{"recipient": "demo-device-token", "fcm_recipient": "demo-device-token", "sms_recipient": "+910000000000", "email_recipient": "operator@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4", "duration_minutes": 15}}, "verification_delay_seconds": 4}},
		{Type: "crop.advisory", Source: "Nashik / Vineyard 22", Severity: "info", IdempotencyKey: "demo/advisory/vineyard22", Data: map[string]any{"recipient": "demo-device-token"}},
		{Type: "disease.risk.critical", Source: "Pune / Plot 51", Severity: "high", IdempotencyKey: "demo/disease/plot51", Data: map[string]any{"recipient": "demo-device-token", "sms_recipient": "+910000000001", "email_recipient": "agronomist@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "inspection.create", "payload": map[string]any{"plot": "51"}}, "verification_delay_seconds": 5}},
		{Type: "fertigation.required", Source: "Nashik / Block B / Injector 1", Severity: "critical", IdempotencyKey: "demo/fertigation/nashik/b1", Data: map[string]any{"recipient": "demo-device-token", "sms_recipient": "+910000000000", "email_recipient": "operator@example.com", "recommended_action": map[string]any{"target": "farm-controller", "command": "fertigation.start", "payload": map[string]any{"program": "N-P-K-stage3", "duration_minutes": 20}}, "verification_delay_seconds": 4}},
		{Type: "spray.advisory", Source: "Belgaum / Orchard 9", Severity: "info", IdempotencyKey: "demo/spray/orchard9", Data: map[string]any{"recipient": "demo-device-token", "advisory": "Apply fungicide window opens 06:00–09:00"}},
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

// scenarioMeta holds the display copy for each built-in demo scenario —
// used only to seed editable domain.Scenario rows (see SeedScenarios).
// Runtime lookups for /v1/simulate/{scenario} go through the store, not
// this map.
var scenarioMeta = map[string]struct{ label, tag, description string }{
	"irrigation-critical":    {"Critical irrigation", "HAPPY PATH", "Create a critical farm event, notify the operator, approve an idempotent action, then verify controller telemetry."},
	"disease-critical":       {"Critical disease risk", "ALTERNATE WORKFLOW", "Exercise the same reliability contract with a different event and action intent."},
	"fertigation-critical":   {"Critical fertigation", "ALTERNATE WORKFLOW", "FasalJet fertigation program event routed through the critical farm policy."},
	"soil-moisture-critical": {"Soil moisture critical", "ALTERNATE WORKFLOW", "Low soil moisture triggers an irrigation action via the critical farm policy."},
	"pump-control":           {"Pump control", "ALTERNATE WORKFLOW", "Device control event for a pump, routed through the critical farm policy."},
	"spray-advisory":         {"Spray advisory", "ADVISORY", "Non-critical advisory notification — no action approval required."},
	"frost-alert":            {"Frost alert", "ADVISORY", "Non-critical high-severity advisory notification."},
	"crop-advisory":          {"Crop advisory", "ADVISORY", "Non-critical informational advisory notification."},
	"weather-advisory":       {"Weather advisory", "ADVISORY", "Non-critical medium-severity advisory notification."},
	"notification-failure":   {"FCM failure & retry", "PROVIDER FAILURE", "Force the initial FCM attempt to fail. The durable job is retried and can move to the DLQ if the provider never recovers."},
	"verification-failure":   {"Action verification timeout", "PHYSICAL OUTCOME", "Execute the action but deliberately withhold verification. Revati refuses to mark the control loop successful."},
}

// SeedScenarios stores the built-in demo scenario catalog as editable
// domain.Scenario rows (REVATI_DEMO=true only) — admins can edit or delete
// any of these afterward via PUT/DELETE /v1/scenarios/{id}.
func SeedScenarios(ctx context.Context, st store.Store, tenant string, now time.Time) error {
	for _, name := range ScenarioNames() {
		e := Scenario(name, tenant)
		meta := scenarioMeta[name]
		sc := domain.Scenario{
			ID: name, TenantID: tenant, Label: meta.label, Description: meta.description, Tag: meta.tag,
			Type: e.Type, Severity: e.Severity, Source: e.Source, SampleData: e.Data,
			Enabled: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := st.PutScenario(ctx, sc); err != nil {
			return err
		}
	}
	return nil
}

func Scenario(name, tenant string) domain.Event {
	ts := time.Now().UTC().Format("20060102T150405.000000000")
	base := domain.Event{
		TenantID: tenant, Severity: "critical", Source: "Fasal Demo Farm / Zone A4",
		IdempotencyKey: "sim/" + name + "/" + ts,
		Data: map[string]any{
			"recipient": "demo-device-token", "sms_recipient": "+910000000000", "email_recipient": "ops@example.com",
			"recommended_action": map[string]any{
				"target": "farm-controller", "command": "irrigation.start",
				"payload": map[string]any{"zone": "A4", "duration_minutes": 15},
				// The inverse of the action: if its outcome cannot be verified, Revati runs this.
				"compensation": map[string]any{"command": "irrigation.stop", "payload": map[string]any{"zone": "A4"}},
			},
			"verification_delay_seconds": 3,
			"fasal_scenario":             name,
		},
	}
	switch name {
	case "notification-failure":
		base.Type = "irrigation.required"
		base.Data["force_fcm_failure"] = true
	case "verification-failure":
		base.Type = "irrigation.required"
		base.Data["verification_fail"] = true
	case "disease-critical":
		base.Type = "disease.risk.critical"
		base.Source = "Fasal Demo Vineyard / Block 7"
		base.Data["recommended_action"] = map[string]any{"target": "farm-controller", "command": "inspection.create", "payload": map[string]any{"block": "7"}}
	case "fertigation-critical":
		base.Type = "fertigation.required"
		base.Source = "FasalJet Pro / Injector Line 2"
		base.Data["recommended_action"] = map[string]any{"target": "farm-controller", "command": "fertigation.start", "payload": map[string]any{"program": "stage3-npk", "duration_minutes": 18}}
	case "soil-moisture-critical":
		base.Type = "soil.moisture.critical"
		base.Source = "Soil Moisture Unit / Bed 12"
		base.Data["recommended_action"] = map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "Bed12", "duration_minutes": 12, "trigger": "soil_moisture_low"}, "compensation": map[string]any{"command": "irrigation.stop", "payload": map[string]any{"zone": "Bed12"}}}
	case "pump-control":
		base.Type = "device.control.required"
		base.Source = "FasalJet / Pump House"
		base.Data["recommended_action"] = map[string]any{"target": "farm-controller", "command": "pump.start", "payload": map[string]any{"pump_id": "P1", "mode": "auto"}}
	case "spray-advisory":
		base.Type = "spray.advisory"
		base.Severity = "info"
		base.Source = "Main Unit / Disease model"
		delete(base.Data, "recommended_action")
		base.Data["advisory"] = "Fungicide spray window 06:00–09:00 IST"
	case "frost-alert":
		base.Type = "frost.alert"
		base.Severity = "high"
		base.Source = "Main Unit / Microclimate"
		delete(base.Data, "recommended_action")
		base.Data["advisory"] = "Frost risk tonight — protect tender growth"
	case "crop-advisory":
		base.Type = "crop.advisory"
		base.Severity = "info"
		base.Source = "GDD / Growth stage"
		delete(base.Data, "recommended_action")
	case "weather-advisory":
		base.Type = "weather.advisory"
		base.Severity = "medium"
		base.Source = "Main Unit / Weather"
		delete(base.Data, "recommended_action")
	default:
		base.Type = "irrigation.required"
	}
	return base
}
