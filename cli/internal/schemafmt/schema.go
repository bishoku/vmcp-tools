// Package schemafmt renders display-only summaries. Never use these for validation or pinning.
package schemafmt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Options struct {
	Depth                 int
	Inline                bool
	Descriptions          bool
	Path, Find            string
	InputOnly, OutputOnly bool
	Limit                 int
}

type obj = map[string]any

func object(x any) obj     { m, _ := x.(obj); return m }
func list(x any) []any     { a, _ := x.([]any); return a }
func literal(v any) string { b, _ := json.Marshal(v); return string(b) }

var ident = regexp.MustCompile("^[a-zA-Z_][a-zA-Z_0-9]*$")

func name(s string) string {
	if ident.MatchString(s) {
		return s
	}
	return strconv.Quote(s)
}

// Text escapes untrusted catalog text for terminal display.
func Text(s string) string { q := strconv.Quote(s); return q[1 : len(q)-1] }

type node struct {
	kind, suffix string
	fields       []field
	children     []*node
}
type field struct {
	key      string
	optional bool
	value    *node
}

func atom(s string) *node { return &node{kind: s} }

type parser struct {
	root         any
	active       map[string]bool
	left         int
	refBytes     int
	sizes        map[string]int
	partial      bool
	descriptions bool
}

func (p *parser) ref(s string) (any, bool) {
	if s == "#" {
		return p.root, true
	}
	if !strings.HasPrefix(s, "#/") {
		return nil, false
	}
	v := p.root
	for _, k := range strings.Split(s[2:], "/") {
		k = strings.ReplaceAll(strings.ReplaceAll(k, "~1", "/"), "~0", "~")
		var ok bool
		if a, yes := v.([]any); yes {
			i, e := strconv.Atoi(k)
			if e != nil || i < 0 || i >= len(a) {
				return nil, false
			}
			v = a[i]
		} else {
			v, ok = object(v)[k]
			if !ok {
				return nil, false
			}
		}
	}
	return v, true
}
func (p *parser) parse(v any, depth int) *node {
	if p.left <= 0 || depth > 64 {
		p.partial = true
		return atom("…")
	}
	p.left--
	if b, ok := v.(bool); ok {
		if b {
			return atom("any")
		}
		return atom("never")
	}
	m := object(v)
	if m == nil {
		if v != nil {
			p.partial = true
		}
		return atom("unknown")
	}
	if len(m) == 0 {
		return atom("any")
	}
	n := atom("unknown")
	if t, ok := m["type"].(string); ok {
		switch t {
		case "object", "array", "string", "integer", "number", "boolean", "null":
			n.kind = t
		default:
			p.partial = true
		}
	}
	if a := list(m["type"]); len(a) > 0 {
		if len(a) > 7 {
			p.partial = true
			return atom("unknown")
		}
		n.kind = "union"
		for _, t := range a {
			if p.left <= 0 {
				p.partial = true
				break
			}
			sub := obj{"type": t}
			if t == "object" {
				for _, k := range []string{"properties", "required", "additionalProperties"} {
					if v, ok := m[k]; ok {
						sub[k] = v
					}
				}
			}
			if t == "array" {
				sub["items"] = m["items"]
			}
			n.children = append(n.children, p.parse(sub, depth+1))
		}
	} else if n.kind == "object" || m["type"] == nil && m["properties"] != nil {
		n.kind = "object"
		props := object(m["properties"])
		required := map[string]bool{}
		for _, v := range list(m["required"]) {
			if k, ok := v.(string); ok {
				required[k] = true
			}
		}
		for _, k := range slices.Sorted(maps.Keys(props)) {
			if p.left <= 0 {
				p.partial = true
				break
			}
			n.fields = append(n.fields, field{k, !required[k], p.parse(props[k], depth+1)})
		}
		for k := range required {
			if _, ok := props[k]; !ok {
				p.partial = true
			}
		}
		if a, ok := m["additionalProperties"]; ok {
			if a == false {
				n.suffix += " closed"
			} else {
				n.children = append(n.children, p.parse(a, depth+1))
			}
		}
	} else if n.kind == "array" || m["type"] == nil && m["items"] != nil {
		n.kind = "array"
		n.children = []*node{p.parse(m["items"], depth+1)}
	}
	if r, ok := m["$ref"].(string); ok {
		target, found := p.ref(r)
		// Bound repeated expansion even when a tiny reference points to a huge enum.
		if found && !p.active[r] && p.refBytes >= 0 {
			size, ok := p.sizes[r]
			if !ok {
				size = len(literal(target))
				p.sizes[r] = size
			}
			p.refBytes -= size
			found = p.refBytes >= 0
		}
		if !found || p.active[r] || p.refBytes < 0 {
			n = atom("ref(" + strconv.Quote(r) + ")")
			p.partial = true
		} else {
			p.active[r] = true
			n = p.parse(target, depth+1)
			delete(p.active, r)
		}
		for k := range m {
			if !slices.Contains([]string{"$ref", "$defs", "definitions", "description", "title", "default", "$schema"}, k) {
				p.partial = true
			}
		}
	}
	for _, k := range []string{"oneOf", "anyOf", "allOf"} {
		if a := list(m[k]); len(a) > 0 {
			group := atom(k)
			for _, x := range a {
				if p.left <= 0 {
					p.partial = true
					break
				}
				group.children = append(group.children, p.parse(x, depth+1))
			}
			if n.kind != "unknown" {
				group = &node{kind: "allOf", children: []*node{n, group}}
			}
			n = group
		}
	}
	if a := list(m["enum"]); len(a) > 0 {
		if len(n.children) > 0 || len(n.fields) > 0 {
			p.partial = true
		}
		var vals []string
		for _, x := range a {
			vals = append(vals, literal(x))
		}
		n = atom("(" + strings.Join(vals, " | ") + ")")
	}
	if x, ok := m["const"]; ok {
		if len(n.children) > 0 || len(n.fields) > 0 {
			p.partial = true
		}
		n = atom(literal(x))
	}
	if x, ok := m["format"].(string); ok {
		n.suffix += "(" + Text(x) + ")"
	}
	if lo, hi := m["minimum"], m["maximum"]; lo != nil || hi != nil {
		a, b := "", ""
		if lo != nil {
			a = literal(lo)
		}
		if hi != nil {
			b = literal(hi)
		}
		n.suffix += " [" + a + ".." + b + "]"
	}
	for _, k := range []string{"exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "pattern", "minItems", "maxItems", "uniqueItems", "multipleOf"} {
		if x, ok := m[k]; ok {
			n.suffix += " " + k + "=" + literal(x)
		}
	}
	if m["nullable"] == true {
		n.suffix += " | null"
	}
	if x, ok := m["default"]; ok {
		n.suffix += " = " + literal(x)
	}
	if p.descriptions {
		if x, ok := m["description"].(string); ok {
			n.suffix += " (" + strconv.Quote(x) + ")"
		}
	}
	for k := range m {
		switch k {
		case "$schema", "$defs", "definitions", "$ref", "title", "description", "examples", "example", "type", "properties", "required", "additionalProperties", "items", "enum", "const", "format", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "pattern", "minItems", "maxItems", "uniqueItems", "multipleOf", "nullable", "default", "oneOf", "anyOf", "allOf":
		default:
			p.partial = true
		}
	}
	return n
}

// Limit preserves UTF-8 boundaries and marks omitted text.
func Limit(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	const tail = "\n… truncated (narrow the query or raise --max-bytes)"
	i := max - len(tail)
	if i < 0 {
		return "…"
	}
	for i > 0 && s[i]&0xc0 == 0x80 {
		i--
	}
	return s[:i] + tail
}

// Format returns selected paths from the original tree before applying display depth.
func Format(input, output json.RawMessage, o Options) (string, error) {
	if o.Depth < 0 || o.Depth > 64 {
		return "", fmt.Errorf("--depth must be between 0 and 64")
	}
	type part struct {
		label string
		n     *node
	}
	var parts []part
	partial := false
	find := strings.ToLower(o.Find)
	for _, side := range []struct {
		label string
		raw   json.RawMessage
		skip  bool
	}{{"Input", input, o.OutputOnly || o.Path != ""}, {"Output", output, o.InputOnly}} {
		if side.skip {
			continue
		}
		var v any
		if len(side.raw) > 0 {
			dec := json.NewDecoder(bytes.NewReader(side.raw))
			dec.UseNumber()
			if err := dec.Decode(&v); err != nil {
				return "", err
			}
		}
		p := parser{root: v, active: map[string]bool{}, left: 4096, refBytes: 1 << 20, sizes: map[string]int{}, descriptions: o.Descriptions}
		n := p.parse(v, 0)
		partial = partial || p.partial
		if o.Path == "" && o.Find == "" {
			parts = append(parts, part{side.label, n})
			continue
		}
		walk(n, "", func(path, key string, opt bool, x *node) {
			if o.Path != "" && path != o.Path {
				return
			}
			if o.Find != "" && !strings.Contains(strings.ToLower(key), find) {
				return
			}
			if opt {
				path += "?"
			}
			label := side.label + "."
			if strings.HasPrefix(path, "[]") {
				label = side.label
			}
			parts = append(parts, part{label + path, x})
		})
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("no matching field in inspected schema (check array paths such as issues[].id or inspect -o json without filters)")
	}
	w := printer{keys: map[occurrence]fingerprint{}, counts: map[fingerprint]int{}, names: map[fingerprint]string{}, collect: true, inline: o.Inline}
	for _, x := range parts {
		w.render(x.n, o.Depth)
	}
	w.collect = false
	var lines []string
	for _, x := range parts {
		lines = append(lines, x.label+" "+w.render(x.n, o.Depth))
	}
	lines = append(lines, w.defs...)
	if partial {
		lines = append(lines, "… partial schema (references, limits or unsupported constraints). Inspect -o json.")
	}
	return Limit(strings.Join(lines, "\n"), o.Limit), nil
}
