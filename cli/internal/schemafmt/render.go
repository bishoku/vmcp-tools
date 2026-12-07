package schemafmt

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

type fingerprint = [sha256.Size]byte

type occurrence struct {
	n     *node
	depth int
}

// Count expanded shapes first so nested aliases cannot change their parent identity.
type printer struct {
	keys    map[occurrence]fingerprint
	counts  map[fingerprint]int
	names   map[fingerprint]string
	defs    []string
	collect bool
	inline  bool
}

func (w *printer) render(n *node, d int) string {
	s := n.kind
	switch s {
	case "object":
		if d == 0 {
			return "{…}" + n.suffix
		}
		var parts []string
		for _, f := range n.fields {
			k := name(f.key)
			if f.optional {
				k += "?"
			}
			parts = append(parts, k+": "+w.render(f.value, d-1))
		}
		if len(n.children) > 0 {
			parts = append(parts, "[key: string]: "+w.render(n.children[0], d-1))
		}
		s = "{" + strings.Join(parts, ", ") + "}"
		if !w.inline && (len(s) > 88 || strings.Contains(s, "\n")) {
			s = "{\n  " + strings.ReplaceAll(strings.Join(parts, "\n"), "\n", "\n  ") + "\n}"
		}
		pos := occurrence{n, d}
		if w.collect && len(s) >= 64 {
			key := sha256.Sum256([]byte(s))
			w.keys[pos] = key
			w.counts[key]++
		}
		if key := w.keys[pos]; !w.collect && w.counts[key] > 1 {
			id := w.names[key]
			if id == "" {
				id = fmt.Sprintf("Shape%d", len(w.defs)+1)
				w.names[key] = id
				w.defs = append(w.defs, id+" = "+s)
			}
			s = id
		}
	case "array":
		if len(n.children) == 0 {
			return "unknown[]"
		}
		s = w.render(n.children[0], d)
		if n.children[0].suffix != "" {
			s = "(" + s + ")"
		}
		s += "[]"
	case "oneOf", "anyOf", "allOf", "union":
		var a []string
		for _, x := range n.children {
			a = append(a, w.render(x, d))
		}
		if s == "union" {
			s = "(" + strings.Join(a, " | ") + ")"
		} else {
			s += "(" + strings.Join(a, ", ") + ")"
		}
	}
	return s + n.suffix
}

func walk(n *node, path string, visit func(string, string, bool, *node)) {
	for _, f := range n.fields {
		k := name(f.key)
		if path != "" {
			k = path + "." + k
		}
		visit(k, f.key, f.optional, f.value)
		walk(f.value, k, visit)
	}
	for _, x := range n.children {
		next := path
		if n.kind == "array" {
			next += "[]"
		} else if n.kind == "object" {
			next += ".*"
		}
		if next != path {
			visit(next, "", false, x)
		}
		walk(x, next, visit)
	}
}
