// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package catalog ships the generic, non-customer-specific onboarding
// categories every tenant starts with — unlike backend/internal/demo, which
// is Fasal-branded sample data gated behind RELAY_DEMO. Categories seeded
// here are always present so a fresh tenant can pick one and apply it
// instead of building a Policy field-by-field.
package catalog

import (
	"context"
	"time"

	"github.com/zyvorai/relay/backend/internal/domain"
	"github.com/zyvorai/relay/backend/internal/store"
)

// BuiltinCategories returns the generic onboarding templates shipped with
// Relay. Each corresponds to a relay-edge simulator family except Farm,
// whose relay-edge routes mount unconditionally (no family gate to apply).
func BuiltinCategories(tenant string, now time.Time) []domain.Category {
	mk := func(id, name, description, icon, tone, actionTargetKey, actionTargetURL, family string, p domain.Policy) domain.Category {
		p.ID = id + "-policy"
		p.TenantID = tenant
		p.CreatedAt, p.UpdatedAt = now, now
		return domain.Category{
			ID: id, TenantID: tenant, Name: name, Description: description, Icon: icon, Tone: tone,
			PolicyTemplate: p, ActionTargetKey: actionTargetKey, ActionTargetURLPlaceholder: actionTargetURL,
			RelayEdgeFamily: family, Builtin: true, CreatedAt: now, UpdatedAt: now,
		}
	}

	return []domain.Category{
		mk("cat_farm", "Farm", "Irrigation, fertigation, crop and weather advisories, and device control for agricultural sites.", "leaf", "info",
			"farm-controller", "mock://farm-controller", "",
			domain.Policy{
				Name:            "Critical farm action",
				EventTypes:      []string{"irrigation.required", "disease.risk.critical", "fertigation.required", "soil.moisture.critical", "device.control.required"},
				Severities:      []string{"critical", "high"}, InitialChannels: []string{"fcm"},
				AckRequired: true, AckTimeoutSeconds: 8,
				Escalations: []domain.EscalationStep{
					{AfterSeconds: 8, Channel: "sms", Template: "critical_escalation"},
					{AfterSeconds: 12, Channel: "email", Template: "operator_escalation"},
				},
				RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 60, MaxAttempts: 5, Enabled: true,
			}),
		mk("cat_firewater", "Firewater", "Fire suppression and water-system reliability: tank levels, pump/valve health, leak and fire detection.", "flame", "critical",
			"firewater-controller", "mock://firewater-controller", "firewater",
			domain.Policy{
				Name:            "Critical firewater action",
				EventTypes:      []string{"firewater.tank.low", "firewater.pressure.low", "firewater.demand.active", "firewater.pump.fail", "firewater.leak.acoustic", "edge.vision.fire", "edge.gas.alarm"},
				Severities:      []string{"critical", "high"}, InitialChannels: []string{"fcm"},
				AckRequired: true, AckTimeoutSeconds: 8,
				Escalations: []domain.EscalationStep{
					{AfterSeconds: 8, Channel: "sms", Template: "critical_escalation"},
					{AfterSeconds: 12, Channel: "email", Template: "operator_escalation"},
				},
				RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 60, MaxAttempts: 5, Enabled: true,
			}),
		mk("cat_remote_edge", "Remote Edge", "Distributed site connectivity, compute, and physical security — satellite links, edge compute, intrusion.", "radio", "warn",
			"remote-edge-controller", "mock://remote-edge-controller", "remote-edge",
			domain.Policy{
				Name:            "Remote edge reliability",
				EventTypes:      []string{"remote-edge.link.offline", "remote-edge.link.starlink.degraded", "remote-edge.galleon.thermal", "remote-edge.vision.intrusion", "remote-edge.iot.flood"},
				Severities:      []string{"critical", "high"}, InitialChannels: []string{"fcm"},
				AckRequired: true, AckTimeoutSeconds: 10, MaxAttempts: 5, Enabled: true,
			}),
		mk("cat_fleet", "Fleet", "Mobile and distributed asset health: power, robotics, OT security, environmental exceedance.", "truck", "warn",
			"fleet-controller", "mock://fleet-controller", "fleet",
			domain.Policy{
				Name:            "Fleet reliability",
				EventTypes:      []string{"fleet.power.island", "fleet.robot.lost", "fleet.ot.ids", "fleet.env.exceedance", "fleet.dc.thermal", "fleet.access.fault"},
				Severities:      []string{"critical", "high"}, InitialChannels: []string{"fcm"},
				AckRequired: true, AckTimeoutSeconds: 10, MaxAttempts: 5, Enabled: true,
			}),
	}
}

// SeedIfEmpty writes the built-in categories for tenant if it has none yet.
// Unlike demo.Seed, this always runs — it is not gated behind RELAY_DEMO.
func SeedIfEmpty(ctx context.Context, st store.Store, tenant string) error {
	existing, err := st.ListCategories(ctx, tenant)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	for _, c := range BuiltinCategories(tenant, time.Now().UTC()) {
		if err := st.PutCategory(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// BuiltinTenants describes the pre-known tenant shapes offered as one-click
// provisioning templates on the Tenants screen — metadata only (id/name),
// not a full TenantSettings document.
func BuiltinTenants() []domain.Tenant {
	return []domain.Tenant{
		{ID: "demo", Name: "Demo", Description: "General-purpose demo tenant with sample data.", TemplateID: "demo", Builtin: true},
		{ID: "sensors", Name: "Sensors", Description: "Sensor-fleet monitoring tenant (fire/water/edge categories).", TemplateID: "sensors", Builtin: true},
	}
}
