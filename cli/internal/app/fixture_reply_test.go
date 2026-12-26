package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/spf13/cobra"
)

func TestLintProjectedRESTReplies(t *testing.T) {
	const input = `{"type":"object","additionalProperties":false}`
	const array = `{"type":"array","items":{"type":"object","properties":{"id":{"type":"integer"}},"required":["id"],"additionalProperties":false}}`
	tool := contract.Tool{Name: "search", Dependencies: []string{"lots"}, InputSchema: json.RawMessage(input), OutputSchema: json.RawMessage(`{"type":"object","properties":{"result":{"type":"object"}},"required":["result"]}`)}
	for _, tc := range []struct {
		name, output, reply string
		valid               bool
	}{
		{"list", array, `[{"id":1},{"id":2}]`, true},
		{"empty", array, `[]`, true},
		{"missing field", array, `[{}]`, false},
		{"bad second item", array, `[{"id":1},{"id":"2"}]`, false},
		{"wrong root", array, `{"id":1}`, false},
		{"extra envelope", array, `{"result":[]}`, false},
		{"real result property", `{"type":"object","required":["result"]}`, `{"result":[]}`, true},
		{"scalar", `{"type":"string"}`, `"ok"`, true},
		{"invalid scalar", `{"type":"string"}`, `1`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pin, err := dependency.Pin(json.RawMessage(input), json.RawMessage(tc.output))
			if err != nil {
				t.Fatal(err)
			}
			p := project{Bindings: map[string]binding{"lots": {Contract: pin}}}
			s := scenario{Name: "test", Input: json.RawMessage("{}"), Want: json.RawMessage("{}"), Batches: [][]stub{{{Name: "lots", Args: json.RawMessage("{}"), Reply: json.RawMessage(tc.reply)}}}}
			err = s.lint(tool, p, &cobra.Command{})
			if (err == nil) != tc.valid || (err != nil && !strings.Contains(err.Error(), "batch 1 call 1 lots reply:")) {
				t.Fatalf("valid=%v, lint error: %v", tc.valid, err)
			}
		})
	}
}
