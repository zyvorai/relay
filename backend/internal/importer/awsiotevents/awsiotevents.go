// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package awsiotevents converts AWS IoT Events detector models and alarm models into Revati
// policies. AWS IoT Events reached end of support on 20 May 2026.
//
// The two systems differ in kind, so this is a translation with an honest ledger, not a clone:
//
//   - AWS evaluates conditions (`$input.Sensor.temp > 80`) inside the service. Revati does not
//     evaluate conditions: the sender emits an event when its own condition is true. The
//     condition text is preserved on each policy and in the report, and the attributes it
//     reads become a payload schema, so events that lack them are refused.
//   - AWS keeps per-device state (variables, timers). Revati is event-driven and keeps none.
//   - AWS runs actions automatically. Revati asks a person by default (approval "single"), with
//     a verification deadline so an unconfirmed outcome fails loudly. Both are reported.
//
// Every element of the source ends up in the Report as translated, needs review, or not
// translated, with the reason. Nothing is dropped silently.
package awsiotevents

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Options tune the translation.
type Options struct {
	// Channel is the Revati notification channel used where AWS notified through SNS, SQS,
	// Lambda and the like. Default "webhook".
	Channel string
	// Severities applies to policies whose state name gives no hint. Default critical, high.
	Severities []string
	// AckTimeoutSeconds for policies that require acknowledgement. Default 300.
	AckTimeoutSeconds int
}

// Level says how far an element of the source was carried over.
type Level string

const (
	Translated    Level = "translated"
	NeedsReview   Level = "review"
	NotTranslated Level = "not_translated"
)

// Item is one line of the ledger.
type Item struct {
	Level   Level  `json:"level"`
	Where   string `json:"where"`
	Message string `json:"message"`
}

// Result is what Import returns.
type Result struct {
	Source   string           `json:"source"` // detector_model | alarm_model
	Name     string           `json:"name"`
	Policies []domain.Policy  `json:"policies"`
	Samples  []map[string]any `json:"samples"` // one example event per policy
	Items    []Item           `json:"items"`
	Counts   map[Level]int    `json:"counts"`
}

// ---- tolerant JSON access ----
//
// The same model appears with camelCase keys (API and CLI output) and PascalCase keys
// (CloudFormation), so all keys are lower-cased once and looked up that way.

func lowerKeys(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[strings.ToLower(k)] = lowerKeys(e)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = lowerKeys(e)
		}
		return out
	}
	return v
}

func obj(v any, key string) map[string]any {
	m, _ := v.(map[string]any)
	o, _ := m[key].(map[string]any)
	return o
}
func list(v any, key string) []any {
	m, _ := v.(map[string]any)
	l, _ := m[key].([]any)
	return l
}
func str(v any, key string) string {
	m, _ := v.(map[string]any)
	switch s := m[key].(type) {
	case string:
		return s
	case float64:
		return fmt.Sprint(s)
	}
	return ""
}

// findDetector locates a detector model definition in the common wrappers: the bare
// CreateDetectorModel request, DescribeDetectorModel output, or a CloudFormation resource.
func findDetector(root map[string]any) (def map[string]any, name string, ok bool) {
	candidates := []map[string]any{root, obj(root, "detectormodel"), obj(root, "properties")}
	if res := obj(root, "resources"); res != nil {
		keys := make([]string, 0, len(res))
		for k := range res {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r, _ := res[k].(map[string]any)
			if strings.EqualFold(str(r, "type"), "AWS::IoTEvents::DetectorModel") {
				candidates = append(candidates, obj(r, "properties"))
			}
		}
	}
	for _, c := range candidates {
		if c == nil {
			continue
		}
		if d := obj(c, "detectormodeldefinition"); d != nil {
			n := str(c, "detectormodelname")
			if n == "" {
				n = str(obj(c, "detectormodelconfiguration"), "detectormodelname")
			}
			if n == "" {
				n = str(root, "detectormodelname")
			}
			return d, n, true
		}
		if cfg := obj(c, "detectormodelconfiguration"); cfg != nil && obj(c, "detectormodeldefinition") == nil {
			continue
		}
	}
	return nil, "", false
}

func findAlarm(root map[string]any) (m map[string]any, ok bool) {
	candidates := []map[string]any{root, obj(root, "properties")}
	if res := obj(root, "resources"); res != nil {
		keys := make([]string, 0, len(res))
		for k := range res {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r, _ := res[k].(map[string]any)
			if strings.EqualFold(str(r, "type"), "AWS::IoTEvents::AlarmModel") {
				candidates = append(candidates, obj(r, "properties"))
			}
		}
	}
	for _, c := range candidates {
		if c != nil && obj(c, "alarmrule") != nil {
			return c, true
		}
	}
	return nil, false
}

// ---- naming ----

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func dotName(parts ...string) string {
	var out []string
	for _, p := range parts {
		if s := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(p), "-"), "-"); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, ".")
}

// ---- actions ----

type actionClass int

const (
	classBookkeeping actionClass = iota // setVariable, timers: state the source machine kept for itself
	classNotify                         // sns, sqs, lambda, mqtt publish, iotEvents: told someone or something
	classDataSink                       // dynamoDB, firehose, siteWise: stored data
)

// classify returns the action kind (the key of the action object) and its class.
func classify(a map[string]any) (kind string, c actionClass) {
	for k := range a {
		kind = k
		break
	}
	// pick deterministically if several keys are present
	keys := make([]string, 0, len(a))
	for k := range a {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) > 0 {
		kind = keys[0]
	}
	switch kind {
	case "sns", "sqs", "lambda", "iottopicpublish", "iotevents":
		return kind, classNotify
	case "dynamodb", "dynamodbv2", "firehose", "iotsitewise":
		return kind, classDataSink
	default: // setvariable, settimer, cleartimer, resettimer and anything unknown
		return kind, classBookkeeping
	}
}

var actionLabels = map[string]string{
	"sns": "SNS", "sqs": "SQS", "lambda": "Lambda", "iottopicpublish": "IoT topic publish", "iotevents": "IoT Events input",
	"dynamodb": "DynamoDB", "dynamodbv2": "DynamoDB v2", "firehose": "Firehose", "iotsitewise": "IoT SiteWise",
	"setvariable": "setVariable", "settimer": "setTimer", "cleartimer": "clearTimer", "resettimer": "resetTimer",
}

func label(kind string) string {
	if l, ok := actionLabels[kind]; ok {
		return l
	}
	return kind
}

// target returns the most identifying field of an action (an ARN, topic or function) for the ledger.
func target(kind string, a map[string]any) string {
	body, _ := a[kind].(map[string]any)
	for _, k := range []string{"targetarn", "queueurl", "functionarn", "mqtttopic", "inputname", "tablename", "deliverystreamname", "timername", "variablename"} {
		if s := str(body, k); s != "" {
			return s
		}
	}
	return ""
}

// ---- conditions ----

var inputRef = regexp.MustCompile(`\$input\.([A-Za-z0-9_\-]+)\.([A-Za-z0-9_\-\.]+)`)
var variableRef = regexp.MustCompile(`\$variable\.[A-Za-z0-9_\-\.]+`)
var timeoutRef = regexp.MustCompile(`timeout\s*\(`)
var comparison = regexp.MustCompile(`(?:>=|<=|==|!=|>|<)\s*(.+?)\s*(?:&&|\|\||\)|$)`)

type attr struct {
	input, name string
	typ         string // number | boolean | string | "" (unknown)
}

// attrsIn lists the input attributes a condition reads, with a type guessed from what each
// is compared against.
func attrsIn(cond string) []attr {
	var out []attr
	for _, loc := range inputRef.FindAllStringSubmatchIndex(cond, -1) {
		a := attr{input: cond[loc[2]:loc[3]], name: cond[loc[4]:loc[5]]}
		rest := cond[loc[1]:]
		if m := comparison.FindStringSubmatch(rest); m != nil && strings.HasPrefix(strings.TrimSpace(rest), m[0][:1]) {
			lit := strings.TrimSpace(m[1])
			switch {
			case lit == "true" || lit == "false":
				a.typ = "boolean"
			case strings.HasPrefix(lit, "'") || strings.HasPrefix(lit, `"`):
				a.typ = "string"
			case regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`).MatchString(lit):
				a.typ = "number"
			}
		}
		out = append(out, a)
	}
	return out
}

func sampleValue(typ string) any {
	switch typ {
	case "number":
		return 0
	case "boolean":
		return false
	case "string":
		return "example"
	}
	return "example"
}

// schemaAndSample turns the attributes into a payload schema and an example payload. One input
// gives flat attributes; several give a nested object per input so names cannot collide.
func schemaAndSample(attrs []attr) (schema map[string]any, data map[string]any) {
	if len(attrs) == 0 {
		return nil, map[string]any{}
	}
	inputs := map[string]bool{}
	for _, a := range attrs {
		inputs[a.input] = true
	}
	nested := len(inputs) > 1
	props := map[string]any{}
	data = map[string]any{}
	var required []any
	add := func(into map[string]any, a attr, dst map[string]any) {
		p := map[string]any{}
		if a.typ != "" {
			p["type"] = a.typ
		}
		into[a.name] = p
		dst[a.name] = sampleValue(a.typ)
	}
	if !nested {
		seen := map[string]bool{}
		for _, a := range attrs {
			if seen[a.name] {
				continue
			}
			seen[a.name] = true
			add(props, a, data)
			required = append(required, a.name)
		}
		return map[string]any{"type": "object", "required": required, "properties": props}, data
	}
	byInput := map[string][]attr{}
	var order []string
	for _, a := range attrs {
		if _, ok := byInput[a.input]; !ok {
			order = append(order, a.input)
		}
		byInput[a.input] = append(byInput[a.input], a)
	}
	for _, in := range order {
		ip := map[string]any{}
		idata := map[string]any{}
		var ireq []any
		seen := map[string]bool{}
		for _, a := range byInput[in] {
			if seen[a.name] {
				continue
			}
			seen[a.name] = true
			add(ip, a, idata)
			ireq = append(ireq, a.name)
		}
		props[in] = map[string]any{"type": "object", "required": ireq, "properties": ip}
		data[in] = idata
		required = append(required, in)
	}
	return map[string]any{"type": "object", "required": required, "properties": props}, data
}

// ---- severities ----

var criticalHint = regexp.MustCompile(`(?i)alarm|critical|fault|fire|danger|emergency|fail|breach|leak|intrusion`)
var warnHint = regexp.MustCompile(`(?i)warn|elevated|degrad|high|alert|attention|low`)
var recoveryHint = regexp.MustCompile(`(?i)recover|resolv|restor|clear|normal|back.?to.?ok|\bok\b`)

// severitiesFor guesses which severities an event deserves from the names around it. A
// recovery (an event or a transition back to a calm state) is information, however serious the
// state it leaves was.
func severitiesFor(state, next, event string, def []string) ([]string, string) {
	switch {
	case recoveryHint.MatchString(event) || (next != "" && recoveryHint.MatchString(next)):
		return []string{"info"}, fmt.Sprintf("%q looks like a recovery", firstNonEmpty(event, next))
	case criticalHint.MatchString(state):
		return []string{"critical", "high"}, fmt.Sprintf("state name %q suggests a serious condition", state)
	case warnHint.MatchString(state):
		return []string{"high", "medium"}, fmt.Sprintf("state name %q suggests a warning", state)
	}
	return def, "AWS has no severity for detector models; the default was used"
}

func firstNonEmpty(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

// trivial reports whether a condition always holds, so there is nothing to explain about it.
func trivial(cond string) bool {
	c := strings.ToLower(strings.TrimSpace(cond))
	return c == "" || c == "true"
}

// ---- the entry point ----

func (o *Options) defaults() {
	if o.Channel == "" {
		o.Channel = "webhook"
	}
	if len(o.Severities) == 0 {
		o.Severities = []string{"critical", "high"}
	}
	if o.AckTimeoutSeconds <= 0 {
		o.AckTimeoutSeconds = 300
	}
}

type ledger struct{ items []Item }

func (l *ledger) add(level Level, where, format string, args ...any) {
	l.items = append(l.items, Item{Level: level, Where: where, Message: fmt.Sprintf(format, args...)})
}

// Import converts raw JSON (a detector model, an alarm model, or either inside a
// CloudFormation template exported as JSON) into Revati policies.
func Import(raw []byte, opt Options) (Result, error) {
	opt.defaults()
	var parsed any
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	if err := d.Decode(&parsed); err != nil {
		return Result{}, fmt.Errorf("not valid JSON: %w (a CloudFormation YAML template must be converted first, for example with: yq -o=json)", err)
	}
	// json.Number -> float64/string so lookups stay simple
	parsed = numbersToFloat(parsed)
	root, ok := lowerKeys(parsed).(map[string]any)
	if !ok {
		return Result{}, fmt.Errorf("expected a JSON object")
	}
	var res Result
	var l ledger
	switch {
	case func() bool { _, _, f := findDetector(root); return f }():
		def, name, _ := findDetector(root)
		importDetector(def, name, opt, &l, &res)
	case func() bool { _, f := findAlarm(root); return f }():
		m, _ := findAlarm(root)
		importAlarm(m, opt, &l, &res)
	default:
		return Result{}, fmt.Errorf("neither an AWS IoT Events detector model (detectorModelDefinition) nor an alarm model (alarmRule) was found")
	}
	res.Items = l.items
	res.Counts = map[Level]int{}
	for _, it := range res.Items {
		res.Counts[it.Level]++
	}
	if res.Samples == nil {
		res.Samples = []map[string]any{}
	}
	if res.Policies == nil {
		res.Policies = []domain.Policy{}
	}
	return res, nil
}

func numbersToFloat(v any) any {
	switch t := v.(type) {
	case json.Number:
		if f, err := t.Float64(); err == nil {
			return f
		}
		return t.String()
	case map[string]any:
		for k, e := range t {
			t[k] = numbersToFloat(e)
		}
		return t
	case []any:
		for i, e := range t {
			t[i] = numbersToFloat(e)
		}
		return t
	}
	return v
}

// eventSite is one place in a detector model where actions can run.
type eventSite struct {
	state, group, name, condition, next string
	actions                             []any
}

func importDetector(def map[string]any, modelName string, opt Options, l *ledger, res *Result) {
	res.Source = "detector_model"
	if modelName == "" {
		modelName = "detector"
	}
	res.Name = modelName
	states := list(def, "states")
	if len(states) == 0 {
		l.add(NotTranslated, "detectorModelDefinition.states", "the model has no states")
		return
	}
	l.add(NeedsReview, "evaluationMethod / key", "AWS keeps a separate state machine per %q and evaluates inputs itself. Revati is event-driven and keeps no per-device state: the sender decides when to emit an event.", "key")
	var sites []eventSite
	for _, s := range states {
		sname := str(s, "statename")
		for _, g := range []struct{ key, name string }{{"onenter", "onEnter"}, {"oninput", "onInput"}, {"onexit", "onExit"}} {
			block := obj(s, g.key)
			for _, e := range list(block, "events") {
				sites = append(sites, eventSite{state: sname, group: g.name + ".events", name: str(e, "eventname"), condition: str(e, "condition"), actions: list(e, "actions")})
			}
			for _, e := range list(block, "transitionevents") {
				sites = append(sites, eventSite{state: sname, group: g.name + ".transitionEvents", name: str(e, "eventname"), condition: str(e, "condition"), next: str(e, "nextstate"), actions: list(e, "actions")})
			}
		}
	}
	used := map[string]int{}
	for _, st := range sites {
		where := fmt.Sprintf("state %q %s %q", st.state, st.group, st.name)
		var notify, sinks []string
		var targets []string
		for _, ra := range st.actions {
			am, _ := ra.(map[string]any)
			kind, class := classify(am)
			t := target(kind, am)
			desc := label(kind)
			if t != "" {
				desc += " " + t
			}
			switch class {
			case classNotify:
				notify = append(notify, kind)
				targets = append(targets, desc)
			case classDataSink:
				sinks = append(sinks, desc)
			default:
				l.add(NotTranslated, where, "%s: Revati keeps no per-device variables or timers. Use an event's own data, and ack_timeout / escalation steps in a policy for timing.", desc)
			}
		}
		for _, s := range sinks {
			l.add(NotTranslated, where, "%s: Revati is not a data store. Keep this write in your own pipeline; Revati events can be exported (GET /v1/events/export).", s)
		}
		if st.condition != "" {
			for _, v := range variableRef.FindAllString(st.condition, -1) {
				l.add(NotTranslated, where, "the condition reads %s; Revati has no variables, so the sender must fold that into its own decision to emit the event.", v)
			}
			if timeoutRef.MatchString(st.condition) {
				l.add(NotTranslated, where, "the condition uses timeout(): a timer. Revati has no timers; emit an event when the time is up, or use a policy's ack timeout.")
			}
		}
		if len(notify) == 0 {
			if len(st.actions) == 0 && st.next == "" {
				continue // nothing happens here
			}
			if len(sinks) == 0 && len(targets) == 0 {
				continue // pure bookkeeping or an unconditional transition: nothing for Revati to do
			}
			continue
		}

		// A policy per notifying site.
		base := dotName(modelName, st.state, st.name)
		if base == "" {
			base = dotName(modelName, st.state, "event")
		}
		used[base]++
		eventType := base
		if used[base] > 1 {
			eventType = fmt.Sprintf("%s.%d", base, used[base])
		}
		actionLike := false
		for _, k := range notify {
			if k != "sns" {
				actionLike = true
			}
		}
		sev, why := severitiesFor(st.state, st.next, st.name, opt.Severities)
		attrs := attrsIn(st.condition)
		schema, data := schemaAndSample(attrs)
		labels := map[string]string{"source": "aws-iot-events", "aws_model": modelName, "aws_state": st.state, "aws_event": st.name}
		if st.condition != "" {
			labels["aws_condition"] = clip(st.condition, 200)
		}
		if st.next != "" {
			labels["aws_next_state"] = st.next
		}
		p := domain.Policy{
			ID: "aws-" + slug(strings.Join([]string{modelName, st.state, st.name}, "-")), Name: fmt.Sprintf("%s: %s / %s", modelName, st.state, st.name),
			Description: describe(st, targets),
			EventTypes:  []string{eventType}, Severities: sev, InitialChannels: []string{opt.Channel},
			AckRequired: false, MaxAttempts: 5, Enabled: true, Labels: labels, PayloadSchema: schema,
		}
		if used[base] > 1 {
			p.ID = fmt.Sprintf("%s-%d", p.ID, used[base])
		}
		sample := map[string]any{"type": eventType, "severity": sev[0], "source": "migrated:" + modelName, "idempotency_key": "sample-" + slug(eventType), "data": data}
		if actionLike {
			p.Approval = "single"
			p.RequireApproval = true
			p.VerifyDeadlineSeconds = 600
			p.AckRequired = true
			p.AckTimeoutSeconds = opt.AckTimeoutSeconds
			d := sample["data"].(map[string]any)
			d["recommended_action"] = map[string]any{"target": "REPLACE-WITH-ACTION-TARGET", "command": dotName(st.name, "run")}
			l.add(NeedsReview, where, "ran %s automatically in AWS. In Revati a person must approve first (approval: single), the outcome must be confirmed within 10 minutes or it counts as failed, and the sample event carries a placeholder recommended_action: set its target and command, and add verification and a rollback.", strings.Join(targets, ", "))
		} else {
			l.add(Translated, where, "notification through %s becomes policy %q on channel %q", strings.Join(targets, ", "), p.ID, opt.Channel)
		}
		l.add(NeedsReview, where, "severity %v chosen because %s: the sender must set a severity.", sev, why)
		if len(attrs) > 0 {
			l.add(Translated, where, "the condition %q reads %d input attribute(s); events must now carry them (payload schema).", clip(st.condition, 120), len(attrs))
		}
		if !trivial(st.condition) {
			l.add(NeedsReview, where, "Revati does not evaluate the condition %q: the sender must emit event type %q when it is true.", clip(st.condition, 120), eventType)
		} else {
			l.add(NeedsReview, where, "the sender must emit event type %q when the detector would have entered this step.", eventType)
		}
		res.Policies = append(res.Policies, p)
		res.Samples = append(res.Samples, sample)
	}
	if len(res.Policies) == 0 {
		l.add(NotTranslated, "detectorModelDefinition", "no event in the model notifies anyone (no SNS, SQS, Lambda, IoT publish or IoT Events action), so there is nothing to carry over.")
	}
}

func describe(st eventSite, targets []string) string {
	d := fmt.Sprintf("Migrated from AWS IoT Events: state %q, %s %q.", st.state, st.group, st.name)
	if st.condition != "" {
		d += fmt.Sprintf(" AWS condition: %s.", clip(st.condition, 200))
	}
	if st.next != "" {
		d += fmt.Sprintf(" It moved the detector to %q.", st.next)
	}
	if len(targets) > 0 {
		d += " It called: " + strings.Join(targets, ", ") + "."
	}
	return d
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// ---- alarm models ----

var alarmOps = map[string]string{
	"greater": ">", "greater_or_equal": ">=", "less": "<", "less_or_equal": "<=", "equal": "==", "not_equal": "!=",
}

func importAlarm(m map[string]any, opt Options, l *ledger, res *Result) {
	res.Source = "alarm_model"
	name := str(m, "alarmmodelname")
	if name == "" {
		name = "alarm"
	}
	res.Name = name
	where := fmt.Sprintf("alarm model %q", name)
	rule := obj(obj(m, "alarmrule"), "simplerule")
	if rule == nil {
		l.add(NotTranslated, where+" alarmRule", "only simpleRule alarms are understood (an input property compared with a threshold)")
		return
	}
	input := str(rule, "inputproperty")
	op := alarmOps[strings.ToLower(str(rule, "comparisonoperator"))]
	thr := str(rule, "threshold")
	cond := strings.TrimSpace(fmt.Sprintf("%s %s %s", input, op, thr))
	attrs := attrsIn(cond)
	for i := range attrs {
		if attrs[i].typ == "" {
			attrs[i].typ = "number"
		}
	}
	schema, data := schemaAndSample(attrs)

	ack := false
	if af := obj(m, "acknowledgeflow"); af != nil {
		ack, _ = af["enabled"].(bool)
	}
	channels := []string{}
	for _, na := range list(obj(m, "alarmnotification"), "notificationactions") {
		if len(list(na, "smsconfigurations")) > 0 && !contains(channels, "sms") {
			channels = append(channels, "sms")
		}
		if len(list(na, "emailconfigurations")) > 0 && !contains(channels, "email") {
			channels = append(channels, "email")
		}
	}
	if len(channels) == 0 {
		channels = []string{opt.Channel}
		l.add(NeedsReview, where+" notification", "no SMS or email recipients were found; the policy uses channel %q.", opt.Channel)
	} else {
		l.add(NeedsReview, where+" notification", "AWS sent SMS/email to specific recipients through its own notification lambda; Revati uses %v and needs the recipients configured in its providers.", channels)
	}

	var actionKinds []string
	for _, ra := range list(obj(m, "alarmeventactions"), "alarmactions") {
		am, _ := ra.(map[string]any)
		kind, class := classify(am)
		desc := label(kind)
		if t := target(kind, am); t != "" {
			desc += " " + t
		}
		switch class {
		case classNotify:
			actionKinds = append(actionKinds, desc)
		case classDataSink:
			l.add(NotTranslated, where+" alarmActions", "%s: Revati is not a data store; keep this write in your pipeline.", desc)
		default:
			l.add(NotTranslated, where+" alarmActions", "%s has no Revati equivalent.", desc)
		}
	}

	sev := opt.Severities
	if s := str(m, "severity"); s != "" {
		l.add(NeedsReview, where+" severity", "AWS severity %s is a number you defined; Revati uses names. The policy matches %v: the sender must set the severity.", s, sev)
	}
	p := domain.Policy{
		ID: "aws-" + slug(name), Name: name,
		Description: fmt.Sprintf("Migrated from the AWS IoT Events alarm model %q. AWS condition: %s.", name, cond),
		EventTypes:  []string{dotName(name)}, Severities: sev, InitialChannels: channels,
		AckRequired: ack, AckTimeoutSeconds: opt.AckTimeoutSeconds, MaxAttempts: 5, Enabled: true, PayloadSchema: schema,
		Labels: map[string]string{"source": "aws-iot-events", "aws_alarm_model": name, "aws_condition": clip(cond, 200)},
	}
	if !ack {
		p.AckTimeoutSeconds = 0
	}
	sample := map[string]any{"type": p.EventTypes[0], "severity": sev[0], "source": "migrated:" + name, "idempotency_key": "sample-" + slug(name), "data": data}
	if len(actionKinds) > 0 {
		p.Approval = "single"
		p.RequireApproval = true
		p.VerifyDeadlineSeconds = 600
		p.AckRequired = true
		if p.AckTimeoutSeconds == 0 {
			p.AckTimeoutSeconds = opt.AckTimeoutSeconds
		}
		sample["data"].(map[string]any)["recommended_action"] = map[string]any{"target": "REPLACE-WITH-ACTION-TARGET", "command": dotName(name, "run")}
		l.add(NeedsReview, where+" alarmActions", "ran %s automatically in AWS. In Revati a person approves first (approval: single) and the outcome must be confirmed within 10 minutes: set the sample's action target and command, and add verification and a rollback.", strings.Join(actionKinds, ", "))
	}
	l.add(Translated, where, "alarm becomes policy %q (acknowledgement %s)", p.ID, map[bool]string{true: "required, as in AWS acknowledgeFlow", false: "not required"}[ack])
	l.add(NeedsReview, where+" alarmRule", "Revati does not evaluate %q: the sender must emit event type %q when it is true.", cond, p.EventTypes[0])
	if len(attrs) > 0 {
		l.add(Translated, where+" alarmRule", "events must carry %q (payload schema).", attrs[0].name)
	}
	if caps := obj(m, "alarmcapabilities"); caps != nil {
		l.add(NotTranslated, where+" alarmCapabilities", "initialization and activation settings do not apply: Revati has no alarm instances to initialise.")
	}
	res.Policies = append(res.Policies, p)
	res.Samples = append(res.Samples, sample)
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// Markdown renders the ledger for a human.
func (r Result) Markdown() string {
	var b strings.Builder
	title := map[string]string{"detector_model": "detector model", "alarm_model": "alarm model"}[r.Source]
	fmt.Fprintf(&b, "# AWS IoT Events migration: %s %q\n\n", title, r.Name)
	fmt.Fprintf(&b, "%d Revati policies generated. %d translated, %d need your review, %d could not be translated.\n\n",
		len(r.Policies), r.Counts[Translated], r.Counts[NeedsReview], r.Counts[NotTranslated])
	b.WriteString("Revati does not evaluate AWS conditions: whatever sends events must emit one when the condition is true. Review every item below before relying on the result.\n\n")
	for _, sec := range []struct {
		level Level
		title string
	}{{NeedsReview, "Needs your review"}, {NotTranslated, "Not translated"}, {Translated, "Translated"}} {
		var items []Item
		for _, it := range r.Items {
			if it.Level == sec.level {
				items = append(items, it)
			}
		}
		if len(items) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s (%d)\n\n", sec.title, len(items))
		for _, it := range items {
			fmt.Fprintf(&b, "- **%s**: %s\n", it.Where, it.Message)
		}
		b.WriteString("\n")
	}
	if len(r.Policies) > 0 {
		b.WriteString("## Policies\n\n| Policy | Event type | Approval | Channel |\n|---|---|---|---|\n")
		for _, p := range r.Policies {
			ap := p.Approval
			if ap == "" {
				ap = "none"
			}
			fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", p.ID, p.EventTypes[0], ap, strings.Join(p.InitialChannels, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}
