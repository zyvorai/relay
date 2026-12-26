// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package awsiotevents

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/jsonschema"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
)

func load(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func importFile(t *testing.T, name string, opt Options) Result {
	t.Helper()
	r, err := Import(load(t, name), opt)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r
}

func byEvent(r Result, eventType string) (domain.Policy, map[string]any, bool) {
	for i, p := range r.Policies {
		if p.EventTypes[0] == eventType {
			return p, r.Samples[i], true
		}
	}
	return domain.Policy{}, nil, false
}

func hasItem(r Result, level Level, contains string) bool {
	for _, it := range r.Items {
		if it.Level == level && strings.Contains(it.Message+" "+it.Where, contains) {
			return true
		}
	}
	return false
}

func TestDetectorModelBecomesOnePolicyPerNotifyingEvent(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	if r.Source != "detector_model" || r.Name != "TankMonitor" {
		t.Fatalf("source %s name %s", r.Source, r.Name)
	}
	var types []string
	for _, p := range r.Policies {
		types = append(types, p.EventTypes[0])
	}
	// init (only setVariable) notifies nobody; the other three do.
	want := []string{"tankmonitor.normal.levellow", "tankmonitor.alarm.startpump", "tankmonitor.alarm.recovered"}
	if strings.Join(types, ",") != strings.Join(want, ",") {
		t.Fatalf("event types: %v, want %v", types, want)
	}
	if len(r.Samples) != len(r.Policies) {
		t.Fatalf("one sample per policy: %d vs %d", len(r.Samples), len(r.Policies))
	}
}

func TestSNSOnlyEventsStayNotifyOnly(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	p, _, ok := byEvent(r, "tankmonitor.normal.levellow")
	if !ok {
		t.Fatal("missing policy")
	}
	if p.Approval != "" || p.RequireApproval || p.AckRequired || p.VerifyDeadlineSeconds != 0 {
		t.Fatalf("an SNS-only event must stay a plain notification: %+v", p)
	}
	if len(p.InitialChannels) != 1 || p.InitialChannels[0] != "webhook" {
		t.Fatalf("channels: %v", p.InitialChannels)
	}
	if p.Labels["aws_model"] != "TankMonitor" || p.Labels["aws_state"] != "Normal" || p.Labels["aws_event"] != "LevelLow" || p.Labels["aws_next_state"] != "Alarm" ||
		!strings.Contains(p.Labels["aws_condition"], "$input.TankInput.level < 20") {
		t.Fatalf("the original is preserved in labels: %v", p.Labels)
	}
	if !strings.Contains(p.Description, "AWS condition") || !strings.Contains(p.Description, "tank-alerts") {
		t.Fatalf("description: %s", p.Description)
	}
}

func TestActionsAreNotAutoRunBySafeDefault(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	p, sample, ok := byEvent(r, "tankmonitor.alarm.startpump")
	if !ok {
		t.Fatal("missing policy")
	}
	if p.Approval != "single" || !p.RequireApproval || !p.AckRequired || p.AckTimeoutSeconds != 300 || p.VerifyDeadlineSeconds != 600 || p.VerifyAction {
		t.Fatalf("an action AWS ran by itself must need a person and a verification deadline here: %+v", p)
	}
	ra, _ := sample["data"].(map[string]any)["recommended_action"].(map[string]any)
	if ra["target"] != "REPLACE-WITH-ACTION-TARGET" || ra["command"] != "startpump.run" {
		t.Fatalf("the sample must carry an obvious placeholder, not a guess: %v", ra)
	}
	if !hasItem(r, NeedsReview, "approval: single") {
		t.Fatal("the ledger must say the approval default changed")
	}
}

func TestConditionAttributesBecomeAPayloadSchemaAndAConsistentSample(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	p, sample, _ := byEvent(r, "tankmonitor.normal.levellow")
	schema := p.PayloadSchema
	if schema == nil {
		t.Fatal("expected a payload schema")
	}
	props, _ := schema["properties"].(map[string]any)
	level, _ := props["level"].(map[string]any)
	pump, _ := props["pumpOn"].(map[string]any)
	if level["type"] != "number" || pump["type"] != "boolean" {
		t.Fatalf("types should follow the comparisons: level=%v pumpOn=%v", level, pump)
	}
	req, _ := schema["required"].([]any)
	if len(req) != 2 {
		t.Fatalf("required: %v", req)
	}
	// The schema must be one Revati accepts, and the sample must satisfy it.
	v, err := jsonschema.Compile(schema)
	if err != nil {
		t.Fatalf("generated schema is not accepted by Revati: %v", err)
	}
	if viol := v.Validate(sample["data"]); len(viol) != 0 {
		t.Fatalf("the sample event violates its own policy's schema: %v", viol)
	}
	// An event without the attribute is refused.
	if len(v.Validate(map[string]any{"pumpOn": false})) == 0 {
		t.Fatal("a missing attribute must be refused")
	}
}

func TestEveryGeneratedPolicyIsAcceptedByRevati(t *testing.T) {
	for _, f := range []string{"detector.json", "detector.cfn.json", "alarm.json"} {
		r := importFile(t, f, Options{})
		if len(r.Policies) == 0 {
			t.Fatalf("%s: no policies", f)
		}
		ids := map[string]bool{}
		for _, p := range r.Policies {
			if ids[p.ID] {
				t.Errorf("%s: duplicate policy id %s", f, p.ID)
			}
			ids[p.ID] = true
			if _, err := service.ValidateApproval(p); err != nil {
				t.Errorf("%s/%s: approval rejected: %v", f, p.ID, err)
			}
			if p.PayloadSchema != nil {
				if _, err := jsonschema.Compile(p.PayloadSchema); err != nil {
					t.Errorf("%s/%s: schema rejected: %v", f, p.ID, err)
				}
			}
			if p.ID == "" || p.Name == "" || len(p.EventTypes) == 0 || len(p.InitialChannels) == 0 || len(p.Severities) == 0 {
				t.Errorf("%s/%s: incomplete policy %+v", f, p.ID, p)
			}
			for _, e := range p.EventTypes {
				if e != strings.ToLower(e) || strings.ContainsAny(e, " /\\") {
					t.Errorf("%s: event type %q should be a clean lowercase dotted name", f, e)
				}
			}
		}
	}
}

func TestNothingIsDroppedSilently(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	for _, c := range []struct {
		level    Level
		contains string
	}{
		{NotTranslated, "setVariable"},     // variables
		{NotTranslated, "setTimer"},        // timers
		{NotTranslated, "DynamoDB"},        // data sinks
		{NotTranslated, "$variable.count"}, // a condition reading a variable
		{NotTranslated, "timeout()"},       // a timer in a condition
		{NeedsReview, "does not evaluate the condition"},
		{NeedsReview, "per-device state"},
		{NeedsReview, "severity"},
		{Translated, "notification through SNS"},
	} {
		if !hasItem(r, c.level, c.contains) {
			t.Errorf("ledger is missing a %s item mentioning %q", c.level, c.contains)
		}
	}
	if r.Counts[Translated] == 0 || r.Counts[NeedsReview] == 0 || r.Counts[NotTranslated] == 0 {
		t.Fatalf("counts: %v", r.Counts)
	}
}

func TestCloudFormationAndBareFormsGiveTheSamePolicies(t *testing.T) {
	a := importFile(t, "detector.json", Options{})
	b := importFile(t, "detector.cfn.json", Options{})
	if len(a.Policies) != len(b.Policies) {
		t.Fatalf("%d vs %d policies", len(a.Policies), len(b.Policies))
	}
	for i := range a.Policies {
		if a.Policies[i].ID != b.Policies[i].ID || a.Policies[i].EventTypes[0] != b.Policies[i].EventTypes[0] || a.Policies[i].Approval != b.Policies[i].Approval {
			t.Errorf("policy %d differs: %+v vs %+v", i, a.Policies[i], b.Policies[i])
		}
	}
	// DescribeDetectorModel output wraps the definition one level down.
	var raw map[string]any
	_ = json.Unmarshal(load(t, "detector.json"), &raw)
	wrapped, _ := json.Marshal(map[string]any{"detectorModel": map[string]any{"detectorModelDefinition": raw["detectorModelDefinition"], "detectorModelConfiguration": map[string]any{"detectorModelName": "TankMonitor"}}})
	c, err := Import(wrapped, Options{})
	if err != nil || len(c.Policies) != len(a.Policies) || c.Name != "TankMonitor" {
		t.Fatalf("describe-detector-model form: %+v err=%v", c.Name, err)
	}
}

func TestSeverityHintsAndOverrides(t *testing.T) {
	r := importFile(t, "detector.json", Options{Severities: []string{"medium"}})
	alarm, _, _ := byEvent(r, "tankmonitor.alarm.startpump")
	if strings.Join(alarm.Severities, ",") != "critical,high" {
		t.Fatalf("a state called Alarm suggests a serious condition: %v", alarm.Severities)
	}
	normal, _, _ := byEvent(r, "tankmonitor.normal.levellow")
	if strings.Join(normal.Severities, ",") != "medium" {
		t.Fatalf("a state with no hint takes the option: %v", normal.Severities)
	}
	// "Recovered" leaves the Alarm state but is good news, not a second alarm.
	recovered, _, _ := byEvent(r, "tankmonitor.alarm.recovered")
	if strings.Join(recovered.Severities, ",") != "info" {
		t.Fatalf("a recovery is information: %v", recovered.Severities)
	}
}

func TestSeverityHintHelper(t *testing.T) {
	def := []string{"critical", "high"}
	for _, c := range []struct{ state, next, event, want string }{
		{"Alarm", "", "enter", "critical,high"},
		{"Warning", "", "x", "high,medium"},
		{"Idle", "", "x", "critical,high"},
		{"Alarm", "Normal", "x", "info"},
		{"Fault", "", "Resolved", "info"},
		{"Fault", "", "AllClear", "info"},
		{"Fault", "", "Reset", "critical,high"},
		{"Tank", "Okay", "x", "critical,high"}, // "okay" is not the word OK
	} {
		got, _ := severitiesFor(c.state, c.next, c.event, def)
		if strings.Join(got, ",") != c.want {
			t.Errorf("%+v → %v, want %s", c, got, c.want)
		}
	}
}

func TestATriviallyTrueConditionIsNotExplainedAsALogicGap(t *testing.T) {
	r := importFile(t, "detector.json", Options{})
	for _, it := range r.Items {
		if strings.Contains(it.Message, `condition "true"`) {
			t.Fatalf("noise: %+v", it)
		}
	}
	if !hasItem(r, NeedsReview, "when the detector would have entered this step") {
		t.Fatal("an unconditional event still tells the sender when to emit it")
	}
}

func TestChannelOption(t *testing.T) {
	r := importFile(t, "detector.json", Options{Channel: "sms"})
	for _, p := range r.Policies {
		if p.InitialChannels[0] != "sms" {
			t.Fatalf("%s uses %v", p.ID, p.InitialChannels)
		}
	}
}

func TestSeveralInputsGetNestedPayloads(t *testing.T) {
	src := `{"detectorModelName":"Multi","detectorModelDefinition":{"initialStateName":"S","states":[{"stateName":"S","onInput":{"transitionEvents":[
	  {"eventName":"Both","condition":"$input.A.temp > 30 && $input.B.humidity > 70","nextState":"S","actions":[{"sns":{"targetArn":"arn:x"}}]}]}}]}}`
	r, err := Import([]byte(src), Options{})
	if err != nil || len(r.Policies) != 1 {
		t.Fatalf("%v %d", err, len(r.Policies))
	}
	p := r.Policies[0]
	props := p.PayloadSchema["properties"].(map[string]any)
	if props["A"] == nil || props["B"] == nil || props["temp"] != nil {
		t.Fatalf("two inputs must stay separate so names cannot collide: %v", props)
	}
	v, _ := jsonschema.Compile(p.PayloadSchema)
	if viol := v.Validate(r.Samples[0]["data"]); len(viol) != 0 {
		t.Fatalf("sample violates the nested schema: %v", viol)
	}
	data := r.Samples[0]["data"].(map[string]any)
	if data["A"] == nil || data["B"] == nil {
		t.Fatalf("sample: %v", data)
	}
}

func TestTwoEventsWithTheSameNameGetDistinctIdentities(t *testing.T) {
	src := `{"detectorModelName":"M","detectorModelDefinition":{"initialStateName":"S","states":[{"stateName":"S","onInput":{
	  "events":[{"eventName":"notify","condition":"true","actions":[{"sns":{"targetArn":"a"}}]},{"eventName":"notify","condition":"true","actions":[{"sns":{"targetArn":"b"}}]}]}}]}}`
	r, err := Import([]byte(src), Options{})
	if err != nil || len(r.Policies) != 2 {
		t.Fatalf("%v %d", err, len(r.Policies))
	}
	if r.Policies[0].ID == r.Policies[1].ID || r.Policies[0].EventTypes[0] == r.Policies[1].EventTypes[0] {
		t.Fatalf("collision: %s/%s %s/%s", r.Policies[0].ID, r.Policies[1].ID, r.Policies[0].EventTypes[0], r.Policies[1].EventTypes[0])
	}
}

func TestAlarmModel(t *testing.T) {
	r := importFile(t, "alarm.json", Options{})
	if r.Source != "alarm_model" || len(r.Policies) != 1 {
		t.Fatalf("%s %d", r.Source, len(r.Policies))
	}
	p := r.Policies[0]
	if p.EventTypes[0] != "hightemperature" || !p.AckRequired || p.Approval != "single" || p.VerifyDeadlineSeconds != 600 {
		t.Fatalf("policy: %+v", p)
	}
	if strings.Join(p.InitialChannels, ",") != "sms,email" {
		t.Fatalf("sms and email recipients map to those channels: %v", p.InitialChannels)
	}
	props := p.PayloadSchema["properties"].(map[string]any)
	if props["temperature"].(map[string]any)["type"] != "number" {
		t.Fatalf("schema: %v", p.PayloadSchema)
	}
	if !strings.Contains(p.Description, "$input.TemperatureInput.temperature > 80") {
		t.Fatalf("the rule is preserved: %s", p.Description)
	}
	for _, c := range []struct {
		level    Level
		contains string
	}{{NotTranslated, "DynamoDB"}, {NotTranslated, "alarmCapabilities"}, {NeedsReview, "severity 3"}, {NeedsReview, "does not evaluate"}, {Translated, "acknowledgement required"}} {
		if !hasItem(r, c.level, c.contains) {
			t.Errorf("alarm ledger missing %s %q", c.level, c.contains)
		}
	}
}

func TestAlarmWithoutAcknowledgeOrActionsIsAPlainNotification(t *testing.T) {
	src := `{"alarmModelName":"Quiet","alarmRule":{"simpleRule":{"inputProperty":"$input.S.v","comparisonOperator":"LESS","threshold":"5"}}}`
	r, err := Import([]byte(src), Options{})
	if err != nil {
		t.Fatal(err)
	}
	p := r.Policies[0]
	if p.AckRequired || p.Approval != "" || p.AckTimeoutSeconds != 0 || p.InitialChannels[0] != "webhook" {
		t.Fatalf("%+v", p)
	}
}

func TestUnusableInputIsExplained(t *testing.T) {
	if _, err := Import([]byte(`{oops`), Options{}); err == nil || !strings.Contains(err.Error(), "yq") {
		t.Fatalf("invalid JSON should point at converting YAML: %v", err)
	}
	if _, err := Import([]byte(`[1,2]`), Options{}); err == nil {
		t.Fatal("an array is not a model")
	}
	if _, err := Import([]byte(`{"hello":"world"}`), Options{}); err == nil || !strings.Contains(err.Error(), "detectorModelDefinition") {
		t.Fatalf("an unrelated object should say what was expected: %v", err)
	}
	r, err := Import([]byte(`{"detectorModelDefinition":{"states":[]}}`), Options{})
	if err != nil || len(r.Policies) != 0 || !hasItem(r, NotTranslated, "no states") {
		t.Fatalf("empty model: %v %+v", err, r.Items)
	}
	// A model that notifies nobody yields no policies but says why.
	r, _ = Import([]byte(`{"detectorModelDefinition":{"states":[{"stateName":"S","onEnter":{"events":[{"eventName":"e","actions":[{"setVariable":{"variableName":"x","value":"1"}}]}]}}]}}`), Options{})
	if len(r.Policies) != 0 || !hasItem(r, NotTranslated, "nothing to carry over") {
		t.Fatalf("%+v", r.Items)
	}
}

func TestImportIsDeterministicAndMarkdownIsUseful(t *testing.T) {
	a, _ := json.Marshal(importFile(t, "detector.json", Options{}))
	b, _ := json.Marshal(importFile(t, "detector.json", Options{}))
	if string(a) != string(b) {
		t.Fatal("the same input must give byte-identical output (so the result can be reviewed in a diff)")
	}
	md := importFile(t, "detector.json", Options{}).Markdown()
	for _, want := range []string{"# AWS IoT Events migration: detector model \"TankMonitor\"", "3 Revati policies generated", "## Needs your review", "## Not translated", "## Translated", "| aws-tankmonitor-alarm-startpump |", "does not evaluate AWS conditions"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown is missing %q", want)
		}
	}
}
