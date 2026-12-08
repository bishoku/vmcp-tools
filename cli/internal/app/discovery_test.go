package app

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

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
)

func TestExplainDiscovery(t *testing.T) {
	var lists, checks atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/upstreams":
			lists.Add(1)
			fmt.Fprint(w, `{"items":[
 {"kind":"rest","slug":"bitbucket","ownerTeam":"crm","enabled":true,"rest":{"operations":[
 {"name":"repos","method":"GET","enabled":true,"readOnly":false},
 {"name":"create","method":"POST","enabled":true},
 {"name":"paused","method":"GET","enabled":false},
 {"name":"private","method":"GET","enabled":true,"readOnly":true},
 {"name":"public","method":"GET","enabled":true,"readOnly":true}]}},
 {"kind":"rest","slug":"other","enabled":false,"rest":{"operations":[]}},
 {"kind":"mcp","slug":"ignored"}]}`)
		case "/api/v1/composite-options":
			checks.Add(1)
			fmt.Fprint(w, `{"targets":[{"upstream":"bitbucket","operations":["public"]}]}`)
		default:
			http.Error(w, "unexpected", 500)
		}
	}))
	defer srv.Close()
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "token")
	if err := Run([]string{"config", "set-context", "test", "--server", srv.URL}); err != nil {
		t.Fatal(err)
	}
	search := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		c := dependencyCommands(&console.Options{})
		c.SetOut(&out)
		c.SetArgs(append([]string{"search"}, args...))
		if err := c.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	text := search("BITBUCKET", "--explain")
	for _, want := range []string{"Read-only disabled", "POST unsupported", "Operation disabled", "owner policy unchecked"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	if strings.Contains(text, "other") || lists.Load() != 1 || checks.Load() != 0 {
		t.Fatal(text)
	}
	plain := search("--team", "crm", "-o", "json")
	if strings.Contains(plain, "private") || !strings.Contains(plain, "public") || lists.Load() != 1 || checks.Load() != 1 {
		t.Fatal(plain)
	}
	raw := search("--team", "crm", "--explain", "-o", "json")
	var rows []explanation
	if err := json.Unmarshal([]byte(raw), &rows); err != nil || len(rows) != 6 {
		t.Fatal(raw)
	}
	for _, row := range rows {
		if row.Eligible != (row.Operation == "public") {
			t.Fatal(row)
		}
	}
	if !strings.Contains(raw, "Excluded by gateway") || !strings.Contains(raw, "Upstream disabled") {
		t.Fatal(raw)
	}
	if strings.TrimSpace(search("missing", "--explain", "-o", "json")) != "[]" {
		t.Fatal("unexpected empty JSON")
	}
}

func TestEmptySelectionExplainsReadOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"items":[{"kind":"rest","slug":"bitbucket","enabled":true,"rest":{"operations":[{"name":"repos","method":"GET","enabled":true}]}}]}`)
	}))
	defer srv.Close()
	t.Chdir(t.TempDir())
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "token")
	if err := Run([]string{"config", "set-context", "test", "--server", srv.URL}); err != nil {
		t.Fatal(err)
	}
	if err := initialize([]string{"example.org/demo"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("demo")
	err := Run([]string{"composite-rest", "dependency", "add"})
	if err == nil || !strings.Contains(err.Error(), "Read-only disabled") || !strings.Contains(err.Error(), "--explain") {
		t.Fatal(err)
	}
}

func TestBatchSignatures(t *testing.T) {
	var catalogs atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/composite-options":
			fmt.Fprint(w, `{"targets":[{"upstream":"a","operations":["one","two"]},{"upstream":"b","operations":["one"]},{"upstream":"excluded","operations":["one"]}]}`)
		case "/api/v1/upstreams/a/tools", "/api/v1/upstreams/b/tools":
			catalogs.Add(1)
			fmt.Fprint(w, `{"items":[{"name":"one","inputSchema":{},"outputSchema":{"properties":{"result":{"type":"string"}}}},{"name":"two","inputSchema":{},"outputSchema":{"properties":{"result":{"properties":{"result":{"type":"integer"}}}}}}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "fixture")
	if err := Run([]string{"config", "set-context", "test", "--server", srv.URL}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := dependencyCommands(&console.Options{})
	c.SetOut(&out)
	c.SetArgs([]string{"search", "--tenant", "--upstream", "a,b", "--signatures"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	if catalogs.Load() != 2 || !strings.Contains(out.String(), "a.two(any) -> {result?: integer}") || !strings.Contains(out.String(), "b.one(any) -> string") {
		t.Fatal(catalogs.Load(), out.String())
	}
}
