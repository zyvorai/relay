package demo

import (
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/relay/backend/internal/domain"
)

func TestScenarioCatalogCoversFasalSurface(t *testing.T) {
	want := map[string]struct {
		typ      string
		severity string
		command  string
	}{
		"irrigation-critical":    {typ: "irrigation.required", severity: "critical", command: "irrigation.start"},
		"disease-critical":       {typ: "disease.risk.critical", severity: "critical", command: "inspection.create"},
		"fertigation-critical":   {typ: "fertigation.required", severity: "critical", command: "fertigation.start"},
		"soil-moisture-critical": {typ: "soil.moisture.critical", severity: "critical", command: "irrigation.start"},
		"pump-control":           {typ: "device.control.required", severity: "critical", command: "pump.start"},
		"spray-advisory":         {typ: "spray.advisory", severity: "info", command: ""},
		"frost-alert":            {typ: "frost.alert", severity: "high", command: ""},
		"crop-advisory":          {typ: "crop.advisory", severity: "info", command: ""},
		"weather-advisory":       {typ: "weather.advisory", severity: "medium", command: ""},
		"notification-failure":   {typ: "irrigation.required", severity: "critical", command: "irrigation.start"},
		"verification-failure":   {typ: "irrigation.required", severity: "critical", command: "irrigation.start"},
	}
	for name, exp := range want {
		e := Scenario(name, "fasal-demo")
		if e.Type != exp.typ {
			t.Fatalf("%s: type=%s want %s", name, e.Type, exp.typ)
		}
		if e.Severity != exp.severity {
			t.Fatalf("%s: severity=%s want %s", name, e.Severity, exp.severity)
		}
		if e.TenantID != "fasal-demo" {
			t.Fatalf("%s: tenant=%s", name, e.TenantID)
		}
		if !strings.Contains(e.IdempotencyKey, name) {
			t.Fatalf("%s: idempotency key missing scenario name: %s", name, e.IdempotencyKey)
		}
		if exp.command != "" {
			raw, _ := e.Data["recommended_action"].(map[string]any)
			if raw == nil {
				t.Fatalf("%s: missing recommended_action", name)
			}
			if cmd, _ := raw["command"].(string); cmd != exp.command {
				t.Fatalf("%s: command=%s want %s", name, cmd, exp.command)
			}
			if tgt, _ := raw["target"].(string); tgt != "farm-controller" {
				t.Fatalf("%s: target=%s", name, tgt)
			}
		}
	}
}

func TestScenarioListMatchesOpenAPI(t *testing.T) {
	got := ScenarioNames()
	if len(got) < 11 {
		t.Fatalf("expected >=11 fasal scenarios, got %d: %v", len(got), got)
	}
	for _, n := range got {
		e := Scenario(n, "t")
		if e.Type == "" {
			t.Fatalf("empty type for %s", n)
		}
	}
}

func TestFasalPoliciesCoverEventTypes(t *testing.T) {
	now := time.Now().UTC()
	critical, advisory := FasalPolicies("fasal-demo", now)
	critTypes := map[string]bool{}
	for _, tpe := range critical.EventTypes {
		critTypes[tpe] = true
	}
	for _, need := range []string{"irrigation.required", "disease.risk.critical", "fertigation.required", "soil.moisture.critical", "device.control.required"} {
		if !critTypes[need] {
			t.Fatalf("critical policy missing %s", need)
		}
	}
	advTypes := map[string]bool{}
	for _, tpe := range advisory.EventTypes {
		advTypes[tpe] = true
	}
	for _, need := range []string{"crop.advisory", "weather.advisory", "spray.advisory", "frost.alert", "pest.advisory"} {
		if !advTypes[need] {
			t.Fatalf("advisory policy missing %s", need)
		}
	}
	if !critical.AckRequired || !critical.RequireApproval || !critical.VerifyAction {
		t.Fatal("critical policy must require ack, approval, verify")
	}
	if advisory.AckRequired || advisory.RequireApproval {
		t.Fatal("advisory policy must not require ack/approval")
	}
	_ = domain.Policy{}
}
