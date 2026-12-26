// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package jsonschema validates event payloads against a deliberately small
// subset of JSON Schema, with no external dependency.
//
// Supported keywords: type, required, properties, additionalProperties (true or
// false), enum, const, minimum, maximum, exclusiveMinimum, exclusiveMaximum,
// minLength, maxLength, pattern (Go RE2, so matching is linear time), items (a
// single schema), minItems, maxItems. Annotations (title, description, default,
// examples, $comment) are accepted and ignored.
//
// Compile REJECTS any other keyword ($ref, oneOf, format, ...). Silently
// ignoring a keyword would let a policy claim validation it does not perform.
package jsonschema

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// MaxSchemaBytes bounds a stored schema's JSON size.
	MaxSchemaBytes = 64 << 10
	maxDepth       = 16
	maxPattern     = 512
	// MaxViolations caps how many problems Validate reports.
	MaxViolations = 20
)

var annotations = map[string]bool{"title": true, "description": true, "default": true, "examples": true, "$comment": true}

var validators = map[string]bool{
	"type": true, "required": true, "properties": true, "additionalProperties": true, "enum": true, "const": true,
	"minimum": true, "maximum": true, "exclusiveMinimum": true, "exclusiveMaximum": true,
	"minLength": true, "maxLength": true, "pattern": true, "items": true, "minItems": true, "maxItems": true,
}

var typeNames = map[string]bool{"string": true, "number": true, "integer": true, "boolean": true, "object": true, "array": true, "null": true}

// Validator is a compiled schema. Safe for concurrent use.
type Validator struct {
	root     map[string]any
	patterns map[string]*regexp.Regexp
}

// Compile checks the schema itself and prepares it for validation.
func Compile(schema map[string]any) (*Validator, error) {
	if len(schema) == 0 {
		return nil, fmt.Errorf("schema is empty")
	}
	if b, err := json.Marshal(schema); err != nil || len(b) > MaxSchemaBytes {
		return nil, fmt.Errorf("schema is larger than %d bytes", MaxSchemaBytes)
	}
	v := &Validator{root: schema, patterns: map[string]*regexp.Regexp{}}
	if err := v.check(schema, "schema", 0); err != nil {
		return nil, err
	}
	return v, nil
}

func (v *Validator) check(s map[string]any, path string, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("%s: nested deeper than %d levels", path, maxDepth)
	}
	for _, key := range sortedKeys(s) {
		val := s[key]
		at := path + "." + key
		switch {
		case annotations[key]:
		case !validators[key]:
			return fmt.Errorf("%s: unsupported keyword %q (supported: type, required, properties, additionalProperties, enum, const, minimum, maximum, exclusiveMinimum, exclusiveMaximum, minLength, maxLength, pattern, items, minItems, maxItems)", at, key)
		}
		switch key {
		case "type":
			names, ok := stringList(val)
			if !ok || len(names) == 0 {
				return fmt.Errorf("%s: must be a type name or a list of type names", at)
			}
			for _, n := range names {
				if !typeNames[n] {
					return fmt.Errorf("%s: unknown type %q", at, n)
				}
			}
		case "required":
			// A bare string is a valid stringList for "type" but not here.
			if _, isString := val.(string); isString {
				return fmt.Errorf("%s: must be a list of property names", at)
			}
			if _, ok := stringList(val); !ok {
				return fmt.Errorf("%s: must be a list of property names", at)
			}
		case "properties":
			props, ok := val.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: must be an object of schemas", at)
			}
			for _, name := range sortedKeys(props) {
				sub, ok := props[name].(map[string]any)
				if !ok {
					return fmt.Errorf("%s.%s: must be a schema object", at, name)
				}
				if err := v.check(sub, at+"."+name, depth+1); err != nil {
					return err
				}
			}
		case "additionalProperties":
			if _, ok := val.(bool); !ok {
				return fmt.Errorf("%s: must be true or false", at)
			}
		case "enum":
			if list, ok := val.([]any); !ok || len(list) == 0 {
				return fmt.Errorf("%s: must be a non-empty list", at)
			}
		case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum":
			if _, ok := number(val); !ok {
				return fmt.Errorf("%s: must be a number", at)
			}
		case "minLength", "maxLength", "minItems", "maxItems":
			n, ok := number(val)
			if !ok || n < 0 || n != math.Trunc(n) {
				return fmt.Errorf("%s: must be a non-negative integer", at)
			}
		case "pattern":
			p, ok := val.(string)
			if !ok || len(p) > maxPattern {
				return fmt.Errorf("%s: must be a string of at most %d characters", at, maxPattern)
			}
			re, err := regexp.Compile(p)
			if err != nil {
				return fmt.Errorf("%s: invalid pattern: %v", at, err)
			}
			v.patterns[p] = re
		case "items":
			sub, ok := val.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: must be a single schema object", at)
			}
			if err := v.check(sub, at, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// Validate returns human-readable violations (empty when data conforms). Paths
// are rooted at "data", for example "data.zone".
func (v *Validator) Validate(data any) []string {
	var out []string
	v.walk(v.root, data, "data", &out)
	return out
}

func (v *Validator) add(out *[]string, path, msg string) {
	if len(*out) < MaxViolations {
		*out = append(*out, path+": "+msg)
	}
}

func (v *Validator) walk(s map[string]any, data any, path string, out *[]string) {
	if names, ok := stringList(s["type"]); ok && len(names) > 0 {
		match := false
		for _, n := range names {
			if typeMatches(n, data) {
				match = true
				break
			}
		}
		if !match {
			v.add(out, path, fmt.Sprintf("must be %s, got %s", strings.Join(names, " or "), typeOf(data)))
			return // deeper checks assume the right type
		}
	}
	if enum, ok := s["enum"].([]any); ok {
		found := false
		for _, e := range enum {
			if jsonEqual(e, data) {
				found = true
				break
			}
		}
		if !found {
			v.add(out, path, "must be one of "+compact(enum))
		}
	}
	if c, ok := s["const"]; ok && !jsonEqual(c, data) {
		v.add(out, path, "must equal "+compact(c))
	}

	switch d := data.(type) {
	case map[string]any:
		if req, ok := stringList(s["required"]); ok {
			for _, name := range req {
				if _, present := d[name]; !present {
					v.add(out, path+"."+name, "required property is missing")
				}
			}
		}
		props, _ := s["properties"].(map[string]any)
		for _, name := range sortedKeys(props) {
			if val, present := d[name]; present {
				if sub, ok := props[name].(map[string]any); ok {
					v.walk(sub, val, path+"."+name, out)
				}
			}
		}
		if allow, ok := s["additionalProperties"].(bool); ok && !allow {
			for _, name := range sortedKeys(d) {
				if _, declared := props[name]; !declared {
					v.add(out, path+"."+name, "property is not allowed")
				}
			}
		}
	case []any:
		if n, ok := number(s["minItems"]); ok && float64(len(d)) < n {
			v.add(out, path, fmt.Sprintf("must have at least %v items", n))
		}
		if n, ok := number(s["maxItems"]); ok && float64(len(d)) > n {
			v.add(out, path, fmt.Sprintf("must have at most %v items", n))
		}
		if sub, ok := s["items"].(map[string]any); ok {
			for i, el := range d {
				v.walk(sub, el, fmt.Sprintf("%s[%d]", path, i), out)
			}
		}
	case string:
		length := float64(utf8.RuneCountInString(d))
		if n, ok := number(s["minLength"]); ok && length < n {
			v.add(out, path, fmt.Sprintf("must be at least %v characters", n))
		}
		if n, ok := number(s["maxLength"]); ok && length > n {
			v.add(out, path, fmt.Sprintf("must be at most %v characters", n))
		}
		if p, ok := s["pattern"].(string); ok {
			if re := v.patterns[p]; re != nil && !re.MatchString(d) {
				v.add(out, path, fmt.Sprintf("must match pattern %q", p))
			}
		}
	default:
		if f, ok := number(data); ok {
			if n, ok := number(s["minimum"]); ok && f < n {
				v.add(out, path, fmt.Sprintf("must be >= %v", n))
			}
			if n, ok := number(s["maximum"]); ok && f > n {
				v.add(out, path, fmt.Sprintf("must be <= %v", n))
			}
			if n, ok := number(s["exclusiveMinimum"]); ok && f <= n {
				v.add(out, path, fmt.Sprintf("must be > %v", n))
			}
			if n, ok := number(s["exclusiveMaximum"]); ok && f >= n {
				v.add(out, path, fmt.Sprintf("must be < %v", n))
			}
		}
	}
}

// ---- helpers ----

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// stringList reads a string or a list of strings.
func stringList(v any) ([]string, bool) {
	switch t := v.(type) {
	case string:
		return []string{t}, true
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	case []string:
		return t, true
	}
	return nil, false
}

// number reads any JSON-ish number (float64, json.Number, ints).
func number(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int32:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	}
	return 0, false
}

func typeOf(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	default:
		if f, ok := number(t); ok {
			if f == math.Trunc(f) {
				return "integer"
			}
			return "number"
		}
		return reflect.TypeOf(v).String()
	}
}

func typeMatches(name string, v any) bool {
	switch name {
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "null":
		return v == nil
	case "number":
		_, ok := number(v)
		return ok
	case "integer":
		f, ok := number(v)
		return ok && f == math.Trunc(f)
	}
	return false
}

// normalize converts every number to float64 so 1, 1.0 and json.Number("1") compare equal.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = normalize(e)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = normalize(e)
		}
		return out
	default:
		if f, ok := number(v); ok {
			return f
		}
		return v
	}
}

func jsonEqual(a, b any) bool { return reflect.DeepEqual(normalize(a), normalize(b)) }

func compact(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	if len(b) > 120 {
		return string(b[:117]) + "..."
	}
	return string(b)
}
