package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestManagementProject(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOWORK", "off")
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "test-secret")
	var changed, denied atomic.Bool
	const provider = `{"slug":"crm","kind":"rest","enabled":true,"rest":{"operations":[{"name":"lookup","enabled":true,"method":"GET","readOnly":true,"path":"/customers/{id}"}]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" || denied.Load() {
			w.WriteHeader(403)
			fmt.Fprint(w, `{"code":"denied","detail":"test-secret"}`)
			return
		}
		switch r.URL.Path {
		case "/api/v1/me":
			fmt.Fprint(w, `{"name":"dev"}`)
		case "/api/v1/upstreams":
			fmt.Fprintf(w, `{"items":[%s]}`, provider)
		case "/api/v1/upstreams/crm":
			fmt.Fprint(w, provider)
		case "/api/v1/composite-options":
			if r.URL.Query().Get("ownerTeam") != "support" || r.URL.Query().Get("targets") != "true" {
				http.Error(w, "scope", 400)
				return
			}
			fmt.Fprint(w, `{"targets":[{"upstream":"crm","operations":["lookup"]}]}`)
		case "/api/v1/upstreams/crm/tools":
			extra := ""
			if changed.Load() {
				extra = `,"age":{"type":"integer"}`
			}
			fmt.Fprintf(w, `{"items":[{"name":"lookup","inputSchema":{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]},"outputSchema":{"type":"object","properties":{"result":{"type":"object","required":["name"],"properties":{"name":{"type":"string"}%s}}}}}]}`, extra)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	must := func(args ...string) {
		t.Helper()
		if err := Run(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	must("config", "set-context", "dev", "--server", server.URL)
	must("auth", "status")
	t.Run("SDKGuide", exerciseSDKGuide)
	must("upstream", "operations", "crm", "--signatures")
	must("upstream", "operation", "crm", "lookup", "--output-path", "result.name")
	must("upstream", "operation", "crm", "lookup", "-o", "json")
	must("upstream", "get", "crm", "-o", "yaml")
	must("upstream", "list", "-o", "yaml")
	must("upstream", "operation", "crm", "lookup")
	cr := func(a ...string) { t.Helper(); must(append([]string{"composite-rest"}, a...)...) }
	cr("initialize", "example.org/sample")
	t.Chdir("sample")
	cr("tool", "add", "overview")
	dep := func(a ...string) { t.Helper(); cr(append([]string{"dependency"}, a...)...) }
	dep("search")
	dep("search", "--upstream", "crm,other", "--signatures")
	dep("inspect", "crm", "lookup", "--team", "support", "--output-path", "name")
	if Run([]string{"composite-rest", "dependency", "inspect", "crm", "lookup", "--output-path", "result.name"}) == nil {
		t.Fatal("SDK output retained wrapper")
	}
	dep("add", "customer", "--upstream", "crm", "--operation", "lookup", "--tool", "overview", "--team", "support")
	dep("list")
	dep("mock", "customer")
	dep("diff", "--check")
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before := read(config)
	changed.Store(true)
	if Run([]string{"composite-rest", "dependency", "diff", "--check"}) == nil || read(config) != before {
		t.Fatal("drift must fail without writes")
	}
	pinBefore := read(pinPath("customer"))
	dep("sync", "customer", "--dry-run")
	if Run(strings.Fields("composite-rest dependency sync customer --expect-hash stale")) == nil || read(pinPath("customer")) != pinBefore || read(config) != before {
		t.Fatal("preview or hash mismatch changed project")
	}
	denied.Store(true)
	err := Run([]string{"composite-rest", "dependency", "sync"})
	if err == nil || !strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "test-secret") || read(config) != before {
		t.Fatal("unsafe failed sync", err)
	}
	denied.Store(false)
	dep("sync")
	dep("diff", "--check")
	server.Close()
	dep("inspect", "customer", "--find-field", "age")
	dep("inspect", "customer", "-o", "json")
	if !strings.Contains(strings.Join(strings.Fields(read(helper("customer"))), " "), "Age *int64") {
		t.Fatal(read(helper("customer")))
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(toolFile("overview"), `package overview
import "example.org/sample/internal/gen/dependencies/customer"
import "github.com/bishoku/vmcp-tools/sdk"
type Input struct { ID string `+"\x60json:\"id\"\x60"+` }
type Output struct { Name string `+"\x60json:\"name\"\x60"+` }
// @description Look up a customer.
func Handle(c sdk.Context,in Input)(Output,error){
 result,err:=customer.Call(c,customer.Input{ID:in.ID})
 return Output{Name:result.Name},err
}`)
	m, _, err := generate()
	if err != nil || len(m.Tools) != 1 || !slices.Equal(m.Tools[0].Dependencies, []string{"customer"}) {
		t.Fatal(m, err)
	}
	if os.Getenv("VMCP_TEST_TINYGO") == "1" {
		write("internal/tools/overview/testdata/success.json", `[{"tool":"overview","name":"projected","input":{"id":"42"},"batches":[[{"name":"customer","args":{"id":"42"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}]`)
		if err := command(exec.Command("go", "mod", "tidy")); err != nil {
			t.Fatal(err)
		}
		verifyPublish(t)
		cr("build", "--emit-wasm")
		cr("validate")
		cr("mock", "--package", "dist/plugin.vmcp", "--tool", "overview", "--scenario", "projected")
	}
	if Run([]string{"composite-rest", "dependency", "remove", "customer"}) == nil {
		t.Fatal("removed used binding")
	}
	cr("tool", "remove", "overview")
	dep("remove", "customer")
	if _, err := os.Stat(helper("customer")); !os.IsNotExist(err) {
		t.Fatal("stale helpers")
	}
}
