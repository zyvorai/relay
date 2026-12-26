// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package jsonschema

import (
	"encoding/json"
	"strings"
	"testing"
)

// parse decodes JSON the way the HTTP layer does (json.Number for numbers).
func parse(t *testing.T, s string) map[string]any {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var m map[string]any
	if err := d.Decode(&m); err != nil {
		t.Fatalf("bad test json %s: %v", s, err)
	}
	return m
}

func mustCompile(t *testing.T, schema string) *Validator {
	t.Helper()
	v, err := Compile(parse(t, schema))
	if err != nil {
		t.Fatalf("compile %s: %v", schema, err)
	}
	return v
}

const irrigation = `{"type":"object","required":["zone","moisture"],"additionalProperties":false,
 "properties":{"zone":{"type":"string","pattern":"^[A-Z][0-9]+$"},"moisture":{"type":"number","minimum":0,"maximum":100},
 "mode":{"enum":["auto","manual"]},"tags":{"type":"array","items":{"type":"string"},"maxItems":3}}}`

func TestValidPayloadHasNoViolations(t *testing.T) {
	v := mustCompile(t, irrigation)
	for _, data := range []string{
		`{"zone":"A4","moisture":31.5}`,
		`{"zone":"B12","moisture":0,"mode":"auto","tags":["x","y"]}`,
		`{"zone":"C1","moisture":100}`,
	} {
		if got := v.Validate(parse(t, data)); len(got) != 0 {
			t.Errorf("%s: unexpected violations %v", data, got)
		}
	}
}

func TestViolationsAreReportedWithPaths(t *testing.T) {
	v := mustCompile(t, irrigation)
	cases := map[string]string{
		`{"moisture":10}`:                                     "data.zone: required property is missing",
		`{"zone":"A4"}`:                                       "data.moisture: required property is missing",
		`{"zone":"a4","moisture":1}`:                          "data.zone: must match pattern",
		`{"zone":4,"moisture":1}`:                             "data.zone: must be string, got integer",
		`{"zone":"A4","moisture":101}`:                        "data.moisture: must be <= 100",
		`{"zone":"A4","moisture":-0.5}`:                       "data.moisture: must be >= 0",
		`{"zone":"A4","moisture":"wet"}`:                      "data.moisture: must be number, got string",
		`{"zone":"A4","moisture":1,"mode":"x"}`:               `data.mode: must be one of ["auto","manual"]`,
		`{"zone":"A4","moisture":1,"extra":true}`:             "data.extra: property is not allowed",
		`{"zone":"A4","moisture":1,"tags":["a","b","c","d"]}`: "data.tags: must have at most 3 items",
		`{"zone":"A4","moisture":1,"tags":["a",2]}`:           "data.tags[1]: must be string, got integer",
	}
	for data, want := range cases {
		got := v.Validate(parse(t, data))
		found := false
		for _, g := range got {
			if strings.Contains(g, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want a violation containing %q, got %v", data, want, got)
		}
	}
}

func TestAllViolationsAreReportedNotJustTheFirst(t *testing.T) {
	v := mustCompile(t, irrigation)
	got := v.Validate(parse(t, `{"zone":"bad","moisture":500,"extra":1}`))
	if len(got) != 3 {
		t.Fatalf("want 3 violations, got %v", got)
	}
}

func TestTypeKeyword(t *testing.T) {
	v := mustCompile(t, `{"type":["string","null"]}`)
	if got := v.Validate(nil); len(got) != 0 {
		t.Fatalf("null should match: %v", got)
	}
	if got := v.Validate("x"); len(got) != 0 {
		t.Fatalf("string should match: %v", got)
	}
	if got := v.Validate(3.0); len(got) != 1 || !strings.Contains(got[0], "must be string or null, got integer") {
		t.Fatalf("got %v", got)
	}
	integer := mustCompile(t, `{"type":"integer"}`)
	if len(integer.Validate(json.Number("3"))) != 0 || len(integer.Validate(3.0)) != 0 {
		t.Fatal("3 is an integer")
	}
	if len(integer.Validate(json.Number("3.5"))) != 1 {
		t.Fatal("3.5 is not an integer")
	}
	if len(mustCompile(t, `{"type":"number"}`).Validate(json.Number("3.5"))) != 0 {
		t.Fatal("3.5 is a number")
	}
	if len(mustCompile(t, `{"type":"boolean"}`).Validate(true)) != 0 || len(mustCompile(t, `{"type":"boolean"}`).Validate("true")) != 1 {
		t.Fatal("boolean check")
	}
}

func TestNumbersCompareAcrossRepresentations(t *testing.T) {
	v := mustCompile(t, `{"enum":[1,"a",{"k":[1,2]}],"description":"annotations are fine"}`)
	for _, ok := range []any{json.Number("1"), 1.0, 1, "a", map[string]any{"k": []any{json.Number("1"), 2.0}}} {
		if got := v.Validate(ok); len(got) != 0 {
			t.Errorf("%#v should match the enum: %v", ok, got)
		}
	}
	if len(v.Validate(json.Number("2"))) != 1 {
		t.Fatal("2 is not in the enum")
	}
	c := mustCompile(t, `{"const":"on"}`)
	if len(c.Validate("on")) != 0 || len(c.Validate("off")) != 1 {
		t.Fatal("const check")
	}
}

func TestExclusiveBoundsAndLengths(t *testing.T) {
	v := mustCompile(t, `{"type":"object","properties":{"n":{"exclusiveMinimum":0,"exclusiveMaximum":10},"s":{"minLength":2,"maxLength":3}}}`)
	for data, bad := range map[string]bool{
		`{"n":0}`: true, `{"n":10}`: true, `{"n":5}`: false, `{"s":"a"}`: true, `{"s":"abcd"}`: true, `{"s":"ab"}`: false,
		`{"s":"é"}`: true, `{"s":"éé"}`: false, // length counts characters, not bytes
	} {
		if got := len(v.Validate(parse(t, data))) > 0; got != bad {
			t.Errorf("%s: violation=%v want %v", data, got, bad)
		}
	}
}

func TestCompileRejectsWhatItCannotEnforce(t *testing.T) {
	for _, bad := range []string{
		`{"$ref":"#/defs/x"}`,
		`{"oneOf":[{"type":"string"}]}`,
		`{"type":"string","format":"email"}`,
		`{"properties":{"a":{"allOf":[]}}}`,
		`{"type":"nope"}`,
		`{"type":[]}`,
		`{"type":3}`,
		`{"required":"zone"}`,
		`{"required":[1]}`,
		`{"properties":[]}`,
		`{"properties":{"a":3}}`,
		`{"additionalProperties":{"type":"string"}}`,
		`{"enum":[]}`,
		`{"enum":"a"}`,
		`{"minimum":"1"}`,
		`{"minLength":-1}`,
		`{"minLength":1.5}`,
		`{"pattern":"("}`,
		`{"pattern":3}`,
		`{"items":[{"type":"string"}]}`,
		`{"items":3}`,
	} {
		if _, err := Compile(parse(t, bad)); err == nil {
			t.Errorf("Compile(%s) should fail", bad)
		}
	}
	if _, err := Compile(nil); err == nil {
		t.Error("an empty schema must be rejected")
	}
	if _, err := Compile(map[string]any{}); err == nil {
		t.Error("an empty schema must be rejected")
	}
}

func TestCompileErrorNamesTheKeywordAndPath(t *testing.T) {
	_, err := Compile(parse(t, `{"properties":{"zone":{"format":"uuid"}}}`))
	if err == nil || !strings.Contains(err.Error(), "schema.properties.zone.format") || !strings.Contains(err.Error(), "unsupported keyword") {
		t.Fatalf("error should locate the keyword: %v", err)
	}
}

func TestCompileLimitsDepthAndPatternSize(t *testing.T) {
	deep := `{"type":"string"}`
	for i := 0; i < maxDepth+2; i++ {
		deep = `{"properties":{"a":` + deep + `}}`
	}
	if _, err := Compile(parse(t, deep)); err == nil || !strings.Contains(err.Error(), "deeper") {
		t.Fatalf("deep schema should be rejected: %v", err)
	}
	long := strings.Repeat("a", maxPattern+1)
	if _, err := Compile(parse(t, `{"pattern":"`+long+`"}`)); err == nil {
		t.Fatal("an oversized pattern must be rejected")
	}
	big := map[string]any{"description": strings.Repeat("x", MaxSchemaBytes+1)}
	if _, err := Compile(big); err == nil {
		t.Fatal("an oversized schema must be rejected")
	}
}

func TestViolationCountIsCapped(t *testing.T) {
	v := mustCompile(t, `{"type":"array","items":{"type":"string"}}`)
	data := make([]any, 100)
	for i := range data {
		data[i] = 1.0
	}
	if got := v.Validate(data); len(got) != MaxViolations {
		t.Fatalf("want %d violations (capped), got %d", MaxViolations, len(got))
	}
}

func TestAdditionalPropertiesTrueAllowsExtras(t *testing.T) {
	v := mustCompile(t, `{"type":"object","additionalProperties":true,"properties":{"a":{"type":"string"}}}`)
	if got := v.Validate(parse(t, `{"a":"x","b":1}`)); len(got) != 0 {
		t.Fatalf("extras should be allowed: %v", got)
	}
}

func TestWrongTypeSkipsDeeperChecks(t *testing.T) {
	v := mustCompile(t, `{"type":"object","required":["a"]}`)
	got := v.Validate("not an object")
	if len(got) != 1 || !strings.Contains(got[0], "must be object, got string") {
		t.Fatalf("got %v", got)
	}
}

func TestAdversarialPatternIsLinearTime(t *testing.T) {
	// (a+)+$ blows up a backtracking engine; Go's RE2 stays linear.
	v := mustCompile(t, `{"pattern":"^(a+)+$"}`)
	if got := v.Validate(strings.Repeat("a", 5000) + "!"); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}
