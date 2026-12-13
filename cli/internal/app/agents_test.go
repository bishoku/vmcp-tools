package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const exampleGuide = ".agents/skills/vmcp-compose/references/repository-overview.md"

func TestAgentRetrofit(t *testing.T) {
	t.Chdir(t.TempDir())
	run := func(args ...string) error { return Run(append([]string{"composite-rest", "agents"}, args...)) }
	if run("init") == nil {
		t.Fatal("accepted unrelated directory")
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const projectJSON = `{"schemaVersion":2,"name":"existing","version":"1","tools":{},"dependencies":{}}`
	write(config, projectJSON)
	write("AGENTS.md", "local policy")
	write("plugin.json", "existing draft")
	if err := run("init", "--dry-run"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(".agents"); !os.IsNotExist(err) {
		t.Fatal("preview wrote files")
	}
	for range 2 {
		if err := run("init"); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]string{config: projectJSON, "AGENTS.md": "local policy", "plugin.json": "existing draft"} {
		b, err := os.ReadFile(name)
		if err != nil || string(b) != want {
			t.Fatalf("changed %s", name)
		}
	}
	cmd := agentCommands()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"show", "AGENTS.md"})
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "AGENT.md") {
		t.Fatal(err, out.String())
	}
	if _, err := os.Stat(exampleGuide); err != nil {
		t.Fatal(err)
	}
}

func TestAgentDirectoryLink(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Symlink(t.TempDir(), ".github"); err != nil {
		t.Skip(err)
	}
	if installGuides(".", false, &bytes.Buffer{}) == nil {
		t.Fatal("accepted linked directory")
	}
	if _, err := os.Stat(".agents"); !os.IsNotExist(err) {
		t.Fatal("wrote before checking destinations")
	}
}

// Exercise the actual commands, handler and fixture shipped to agents.
func TestRepositoryOverviewGuide(t *testing.T) {
	if os.Getenv("VMCP_TEST_TINYGO") != "1" {
		t.Skip("set VMCP_TEST_TINYGO=1")
	}
	t.Chdir(t.TempDir())
	t.Setenv("GOWORK", "off")
	t.Setenv("VMCP_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "fixture")
	type source struct {
		name   string
		input  string
		output map[string]string
	}
	sources := map[string]source{
		"bitbucket": {"getRepository", "slug", map[string]string{"name": "string", "sonarKey": "string", "jiraKey": "string"}},
		"sonar":     {"getGate", "key", map[string]string{"status": "string"}},
		"jira":      {"countOpen", "project", map[string]string{"total": "integer"}},
	}
	objectSchema := func(fields map[string]string) any {
		props := map[string]any{}
		var required []string
		for key, kind := range fields {
			props[key] = map[string]string{"type": kind}
			required = append(required, key)
		}
		return map[string]any{"type": "object", "properties": props, "required": required}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for slug, s := range sources {
			path := "/api/v1/upstreams/" + slug
			switch r.URL.Path {
			case path:
				fmt.Fprintf(w, `{"slug":%q,"kind":"rest","enabled":true,"rest":{"operations":[{"name":%q,"method":"GET","enabled":true,"readOnly":true}]}}`, slug, s.name)
				return
			case path + "/tools":
				tool := map[string]any{"name": s.name, "inputSchema": objectSchema(map[string]string{s.input: "string"}), "outputSchema": map[string]any{"properties": map[string]any{"result": objectSchema(s.output)}}}
				json.NewEncoder(w).Encode(map[string]any{"items": []any{tool}})
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	must := func(args ...string) {
		t.Helper()
		if err := Run(args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	must("config", "set-context", "demo", "--server", server.URL)
	must("composite-rest", "initialize", "example.org/summary")
	t.Chdir("summary")
	block := func(path, language string, index int) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		blocks := strings.Split(string(b), "```"+language+"\n")
		if len(blocks) <= index {
			t.Fatalf("missing %s block %d in %s", language, index, path)
		}
		rest := blocks[index]
		body, _, end := strings.Cut(rest, "```")
		if !end {
			t.Fatalf("missing %s example in %s", language, path)
		}
		return body
	}
	commands := func(path string, index int) {
		for _, line := range strings.Split(strings.TrimSpace(block(path, "sh", index)), "\n") {
			args := strings.Fields(line)
			if len(args) < 2 || args[0] != "vmcp-tools" {
				t.Fatalf("unexpected command %q", line)
			}
			must(args[1:]...)
		}
	}
	commands(exampleGuide, 1)
	server.Close()
	if err := os.WriteFile("internal/tools/overview/handler_test.go", []byte(block(exampleGuide, "go", 2)), 0600); err != nil {
		t.Fatal(err)
	}
	for name, lang := range map[string]string{toolFile("overview"): "go", "internal/tools/overview/testdata/success.json": "json"} {
		if err := os.WriteFile(name, []byte(block(exampleGuide, lang, 1)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := command(exec.Command("go", "mod", "tidy")); err != nil {
		t.Fatal(err)
	}
	must("composite-rest", "generate")
	commands(".agents/skills/vmcp-verify/SKILL.md", 1)
	commands(".agents/skills/vmcp-verify/SKILL.md", 2)
}

func TestGuideUpdate(t *testing.T) {
	dir := t.TempDir()
	const old = "# vMCP project instructions\n\nRead [AGENT.md](AGENT.md) before working on this plugin. Follow its linked\nproject skills for the requested task, opening the files directly as needed.\n"
	for file, text := range map[string]string{"AGENTS.md": old, "CLAUDE.md": "custom"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, preview := range []bool{true, false, false} {
		var out bytes.Buffer
		if err := syncGuides(dir, preview, true, &out); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
		if err != nil || (preview && string(got) != old) || (!preview && !strings.Contains(string(got), "vmcp-sdk")) {
			t.Fatal(out.String(), err)
		}
		custom, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
		if err != nil || string(custom) != "custom" {
			t.Fatal(err)
		}
	}
}

// Compile both Go blocks exactly as shipped, against a real generated helper.
func exerciseSDKGuide(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	must := func(args ...string) {
		t.Helper()
		if err := Run(append([]string{"composite-rest"}, args...)); err != nil {
			t.Fatal(err)
		}
	}
	must("initialize", "example.org/guide")
	t.Chdir("guide")
	must("tool", "add", "summary")
	must("dependency", "add", "customer", "--upstream", "crm", "--operation", "lookup", "--tool", "summary")
	data, err := os.ReadFile(".agents/skills/vmcp-sdk/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(data), "```go\n")
	if len(blocks) != 3 {
		t.Fatal("expected handler and native test")
	}
	for i, file := range []string{toolFile("summary"), "internal/tools/summary/handler_test.go"} {
		code, _, _ := strings.Cut(blocks[i+1], "```")
		if err = os.WriteFile(file, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = command(exec.Command("go", "mod", "tidy")); err != nil {
		t.Fatal(err)
	}
	must("generate")
	must("test")
	if os.Getenv("VMCP_TEST_TINYGO") == "1" {
		fixture := `[{"tool":"summary","name":"lookup","input":{"id":"42"},"batches":[[{"name":"customer","args":{"id":"42"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}]`
		if err = os.WriteFile("internal/tools/summary/testdata/success.json", []byte(fixture), 0600); err != nil {
			t.Fatal(err)
		}
		must("build")
		must("validate", "dist/plugin.vmcp")
		must("mock", "--package", "dist/plugin.vmcp")
	}
}

func TestV201GuideRefresh(t *testing.T) {
	dir := t.TempDir()
	old := `# vMCP project instructions

Read [AGENT.md](AGENT.md) before working on this plugin. Follow its linked
project skills for the requested task, opening the files directly as needed.

For Go handlers, read the project SDK guide at .agents/skills/vmcp-sdk/SKILL.md from the project root. Use compact discovery before requesting full schemas.

Use CLI v2. Start with vmcp.yaml and the selected internal/tools package. Keep generated clients, contracts and WASM exports under CLI control.
`
	file := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(file, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	for _, preview := range []bool{true, false} {
		var out bytes.Buffer
		if err := syncGuides(dir, preview, true, &out); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if preview && string(data) != old || !preview && !bytes.Contains(data, []byte("status -o json")) {
			t.Fatal(out.String())
		}
	}
	for name := range v201Guides {
		if knownGuide(name, []byte(old+"local instructions")) {
			t.Fatalf("accepted edited %s", name)
		}
	}
}
