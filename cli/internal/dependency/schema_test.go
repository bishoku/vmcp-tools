package dependency

import (
	"strings"
	"testing"
)

func TestContract(t *testing.T) {
	pin := func(in, out string) *Contract {
		t.Helper()
		p, e := Pin([]byte(in), []byte(out))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	a := pin(`{"type":"object","required":["b","a"],"properties":{"a":{"type":"integer","default":9007199254740993},"b":{"type":"boolean"}}}`, `{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"}}}}`)
	b := pin(strings.Replace(string(a.Input), `["a","b"]`, `["b","a"]`, 1), string(a.Output))
	if a.Hash != b.Hash || !strings.Contains(string(a.Input), "9007199254740993") {
		t.Fatal("unstable or lossy pin")
	}
	next := pin(`{"type":"object","properties":{"new":{"type":"string"}},"required":["new"]}`, `{"type":"string"}`)
	if len(Risks(a, next)) < 4 {
		t.Fatal(Risks(a, next))
	}
	src, err := Generate(map[string]*Contract{"lookup": a})
	if err != nil || !strings.Contains(string(src), "[]LookupOutputItem") {
		t.Fatal(string(src), err)
	}
	if _, err = Generate(map[string]*Contract{"a-b": a, "a_b": b}); err == nil {
		t.Fatal("name collision accepted")
	}
	a.Hash = "modified"
	if _, err = Generate(map[string]*Contract{"lookup": a}); err == nil {
		t.Fatal("invalid pin accepted")
	}
}
