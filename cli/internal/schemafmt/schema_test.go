package schemafmt

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const sample = `{"type":"object","required":["issues"],"properties":{"issues":{"type":"array","items":{"type":"object","properties":{"owner":{"$ref":"#/$defs/user"},"state":{"enum":["OPEN","CLOSED"]},"score":{"type":"integer","minimum":0,"maximum":100,"default":0}}}}},"$defs":{"user":{"type":"object","required":["id"],"properties":{"id":{"type":"string","description":"identifier"},"name":{"type":["string","null"]}}}}}`

func TestViews(t *testing.T) {
	for _, tc := range []struct {
		o          Options
		want, omit string
	}{
		{Options{Depth: 1}, "issues: {…}[]", "owner"},
		{Options{Depth: 4}, "score?: integer [0..100] = 0", "identifier"},
		{Options{Depth: 1, Path: "issues[].owner", Descriptions: true}, `id: string ("identifier")`, "score"},
		{Options{Depth: 1, Find: "OwNEr"}, `name?: (string | null)`, "state"},
		{Options{Depth: 1, Find: "state"}, `("OPEN" | "CLOSED")`, "owner"},
	} {
		s, err := Format(nil, []byte(sample), tc.o)
		if err != nil || !strings.Contains(s, tc.want) || strings.Contains(s, tc.omit) {
			t.Fatalf("%+v %q %v", tc, s, err)
		}
	}
	for _, o := range []Options{{Path: "missing"}, {Depth: -1}, {Depth: 65}} {
		if _, err := Format(nil, []byte(sample), o); err == nil {
			t.Fatal(o)
		}
	}
}
func TestReferencesAndBudget(t *testing.T) {
	raw := []byte(`{"properties":{"self":{"$ref":"#"},"remote":{"$ref":"https://invalid.example/schema"},"a":{"$ref":"#/$defs/t"},"b":{"$ref":"#/$defs/t"},"map":{"type":"object","additionalProperties":{"oneOf":[true,false]}}},"$defs":{"t":{"properties":{"firstLongPropertyName":{"type":"integer"},"secondLongPropertyName":{"type":"string","format":"date-time"}}}}}`)
	s, err := Format(nil, raw, Options{Depth: 4, OutputOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"partial schema", "Shape1 =", "a?: Shape1", "b?: Shape1", "oneOf(any, never)", "ref("} {
		if !strings.Contains(s, want) {
			t.Fatal(s)
		}
	}
	if strings.Count(s, "firstLongPropertyName") != 1 || strings.Contains(s, "Input") {
		t.Fatal(s)
	}
	short := Limit(strings.Repeat("ş", 200), 129)
	if len(short) > 129 || !utf8.ValidString(short) || !strings.Contains(short, "truncated") {
		t.Fatal(short)
	}
}
func TestUnknownAndQuotedFields(t *testing.T) {
	s, err := Format(nil, []byte(`{"properties":{"a.b":{"allOf":[{"type":"string"},{"not":false}]},"x\u001b[31m":{"type":"integer","default":9007199254740993}}}`), Options{Depth: 2})
	if err != nil || !strings.Contains(s, "partial schema") || !strings.Contains(s, "9007199254740993") || strings.ContainsRune(s, 27) {
		t.Fatal(s, err)
	}
}
func BenchmarkCompact(b *testing.B) {
	for b.Loop() {
		if _, err := Format(nil, []byte(sample), Options{Depth: 3}); err != nil {
			b.Fatal(err)
		}
	}
}
