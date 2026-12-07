package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/spf13/cobra"
)

func TestCompactCatalog(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/upstreams/sample":
			fmt.Fprint(w, `{"slug":"sample","kind":"rest","enabled":true,"rest":{"operations":[{"name":"a","enabled":true},{"name":"b","enabled":true},{"name":"off","parameters":[{"name":"secret","exposeToMcp":false,"defaultValue":"private"},{"name":"id","in":"path","schema":{"type":"string"}}],"bodySchema":{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}}]}}`)
		case "/api/v1/upstreams/sample/tools":
			calls.Add(1)
			fmt.Fprint(w, `{"items":[{"name":"a","inputSchema":{"properties":{"id":{"type":"string","description":"detail"}}},"outputSchema":{"properties":{"result":{"type":"integer"}}}},{"name":"b"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "fixture")
	run := func(ok bool, args ...string) string {
		t.Helper()
		root := &cobra.Command{Use: "test", SilenceUsage: true, SilenceErrors: true}
		(&Options{}).Install(root)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(args)
		err := root.Execute()
		if (err == nil) != ok {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	run(true, "config", "set-context", "test", "--server", srv.URL)
	run(true, "upstream", "get", "sample")
	run(true, "upstream", "operations", "sample")
	off := run(true, "upstream", "operation", "sample", "off")
	if calls.Load() != 0 || strings.Contains(off, "private") || !strings.Contains(off, "id: string, name: string") {
		t.Fatal(off)
	}
	sig := run(true, "upstream", "operations", "sample", "--signatures")
	if calls.Load() != 1 || !strings.Contains(sig, "a(id?: string)") || !strings.Contains(sig, "b(") {
		t.Fatal(sig)
	}
	args := []string{"upstream", "operation", "sample", "a"}
	compact := run(true, args...)
	if strings.Contains(compact, "detail") || !strings.Contains(compact, "result?: integer") || compact != run(true, append(args, "-o", "compact")...) {
		t.Fatal(compact)
	}
	if !strings.Contains(run(true, append(args, "--descriptions")...), "detail") {
		t.Fatal("missing description")
	}
	raw := run(true, append(args, "-o", "json")...)
	if !json.Valid([]byte(raw)) || !strings.Contains(raw, `"operation"`) || !strings.Contains(raw, `"outputSchema"`) {
		t.Fatal(raw)
	}
	if !strings.Contains(run(true, append(args, "-o", "yaml")...), "outputSchema") {
		t.Fatal("missing YAML schema")
	}
	run(false, append(args, "--depth", "1", "-o", "json")...)
	run(false, append(args, "--input-only", "--output-only")...)
}
