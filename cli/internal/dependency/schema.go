package dependency

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
)

type Contract struct {
	Input  json.RawMessage `json:"input"`
	Output json.RawMessage `json:"output"`
	Hash   string          `json:"hash"`
}

func Decode(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	err := d.Decode(&v)
	return v, err
}

func FromTool(input, output json.RawMessage) (*Contract, error) {
	var wrapper struct{ Properties map[string]json.RawMessage }
	if json.Unmarshal(output, &wrapper) != nil || len(wrapper.Properties["result"]) == 0 {
		return nil, errors.New("expected projected REST outputSchema.properties.result")
	}
	return Pin(input, wrapper.Properties["result"])
}

func Pin(in, out json.RawMessage) (*Contract, error) {
	c := &Contract{}
	for i, b := range []json.RawMessage{in, out} {
		v, err := Decode(b)
		if err != nil {
			return nil, err
		}
		_, obj := v.(map[string]any)
		_, boolean := v.(bool)
		if !obj && (i == 0 || !boolean) {
			return nil, errors.New("invalid schema")
		}
		normalize(v)
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		if i == 0 {
			c.Input = raw
		} else {
			c.Output = raw
		}
	}
	b, _ := json.Marshal(c)
	c.Hash = fmt.Sprintf("sha256:%x", sha256.Sum256(b))
	return c, nil
}

func normalize(v any) {
	m, _ := v.(map[string]any)
	if m == nil {
		return
	}
	if a, ok := m["required"].([]any); ok {
		sort.Slice(a, func(i, j int) bool { return fmt.Sprint(a[i]) < fmt.Sprint(a[j]) })
	}
	for _, key := range []string{"properties", "patternProperties", "$defs", "definitions", "dependentSchemas"} {
		children, _ := m[key].(map[string]any)
		for _, child := range children {
			normalize(child)
		}
	}
	for _, key := range []string{"items", "additionalProperties", "not", "if", "then", "else", "contains", "propertyNames"} {
		normalize(m[key])
	}
	for _, key := range []string{"oneOf", "anyOf", "allOf", "prefixItems"} {
		children, _ := m[key].([]any)
		for _, child := range children {
			normalize(child)
		}
	}
}

func keys(m map[string]any) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func required(m map[string]any, k string) bool {
	a, _ := m["required"].([]any)
	return slices.Contains(a, any(k))
}

func Changes(old, next *Contract) []string {
	changes := []string{}
	var walk func(string, any, any)
	walk = func(path string, a, b any) {
		if reflect.DeepEqual(a, b) {
			return
		}
		left, l := a.(map[string]any)
		right, r := b.(map[string]any)
		if !l || !r {
			changes = append(changes, path+" changed"+valueChange(path, a, b))
			return
		}
		union := map[string]any{}
		for k := range left {
			union[k] = true
		}
		for k := range right {
			union[k] = true
		}
		for _, k := range keys(union) {
			x, was := left[k]
			y, now := right[k]
			p := path + "/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(k)
			switch {
			case !was:
				changes = append(changes, p+" added")
			case !now:
				changes = append(changes, p+" removed")
			default:
				walk(p, x, y)
			}
		}
	}
	a, _ := Decode(old.Input)
	b, _ := Decode(next.Input)
	walk("input", a, b)
	a, _ = Decode(old.Output)
	b, _ = Decode(next.Output)
	walk("output", a, b)
	return changes
}

func Example(b json.RawMessage) any { v, _ := Decode(b); return example(v) }
func example(v any) any {
	m, _ := v.(map[string]any)
	for _, k := range []string{"const", "default"} {
		if val, ok := m[k]; ok {
			return val
		}
	}
	if a, ok := m["enum"].([]any); ok && len(a) > 0 {
		return a[0]
	}
	switch m["type"] {
	case "object":
		props, _ := m["properties"].(map[string]any)
		out := map[string]any{}
		for k, v := range props {
			out[k] = example(v)
		}
		return out
	case "array":
		return []any{example(m["items"])}
	case "string":
		return "example"
	case "number", "integer":
		return 0
	case "boolean":
		return false
	}
	return nil
}

// Highlight directional risks without claiming general JSON Schema compatibility.
func valueChange(path string, a, b any) string {
	if strings.HasSuffix(path, "/type") {
		return fmt.Sprintf(" from %v to %v (potentially breaking)", a, b)
	}
	if strings.HasSuffix(path, "/required") {
		return fmt.Sprintf(" from %v to %v", a, b)
	}
	return ""
}

func Risks(old, next *Contract) []string {
	risks := []string{}
	var visit func(string, any, any, bool)
	visit = func(path string, a, b any, input bool) {
		left, _ := a.(map[string]any)
		right, _ := b.(map[string]any)
		if left == nil || right == nil {
			return
		}
		if !reflect.DeepEqual(left["type"], right["type"]) {
			risks = append(risks, path+" type changed")
		}
		l, _ := left["properties"].(map[string]any)
		r, _ := right["properties"].(map[string]any)
		for _, k := range keys(l) {
			v, ok := r[k]
			if !ok {
				risks = append(risks, path+"."+k+" removed")
				continue
			}
			if !input && required(left, k) && !required(right, k) {
				risks = append(risks, path+"."+k+" no longer required")
			}
			visit(path+"."+k, l[k], v, input)
		}
		if input {
			for _, k := range keys(r) {
				if required(right, k) && !required(left, k) {
					risks = append(risks, path+"."+k+" now required")
				}
			}
		}
		if left["items"] != nil {
			visit(path+"[]", left["items"], right["items"], input)
		}
	}
	a, _ := Decode(old.Input)
	b, _ := Decode(next.Input)
	visit("input", a, b, true)
	a, _ = Decode(old.Output)
	b, _ = Decode(next.Output)
	visit("output", a, b, false)
	return risks
}
