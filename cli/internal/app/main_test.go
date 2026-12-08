package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bishoku/vmcp-tools/internal/toolschema"
)

func TestInit(t *testing.T) {
	d := filepath.Join(t.TempDir(), "example")
	if err := Run([]string{"composite-rest", "initialize", "example.org/example", d}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", entry, "cmd/plugin/main.go", config, "AGENT.md", "AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md", ".agents/skills/vmcp-compose/SKILL.md", ".agents/skills/vmcp-sdk/SKILL.md", ".agents/skills/vmcp-verify/SKILL.md", exampleGuide} {
		if _, err := os.Stat(filepath.Join(d, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := initialize([]string{"example.org/example", d}); err == nil {
		t.Fatal("overwrote existing directory")
	}
}

func TestInvalidPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.vmcp")
	for _, data := range []string{`{}`, `{}{}`, `{"unknown":true}`, `{"manifest":{"abi":"c0","name":"x","version":"1","dependencies":["a"]},"wasm":"AAAA"}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := Run([]string{"composite-rest", "validate", path}); err == nil {
			t.Fatal("accepted", data)
		}
	}
}

func TestToolLifecycle(t *testing.T) {
	t.Chdir(t.TempDir())
	cli := func(args ...string) {
		t.Helper()
		if err := Run(append([]string{"composite-rest"}, args...)); err != nil {
			t.Fatal(err)
		}
	}
	cli("initialize", "example.org/demo")
	t.Chdir("demo")
	cli("tool", "add", "lookup")
	draft, _, err := generate()
	if err != nil || len(draft.Tools) != 1 || draft.Tools[0].Description != "" {
		t.Fatalf("unexpected draft description: %+v %v", draft, err)
	}
	stub, err := os.ReadFile(toolFile("lookup"))
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range []string{"// ID string `json:\"id\" description:\"Unique customer identifier\"`", "// Name string `json:\"name\" description:\"Customer display name\"`"} {
		if !strings.Contains(string(stub), example) {
			t.Errorf("missing commented example %q", example)
		}
	}
	if strings.Contains(string(draft.Tools[0].InputSchema), `"id"`) || strings.Contains(string(draft.Tools[0].OutputSchema), `"name"`) {
		t.Fatal("commented examples leaked into the manifest")
	}
	if Run([]string{"composite-rest", "tool", "add", "lookup"}) == nil {
		t.Fatal("duplicate accepted")
	}
	src := "package lookup\nimport \"github.com/bishoku/vmcp-tools/sdk\"\ntype Input struct {\nID string `json:\"id\" description:\"Customer identifier\"`\n// Private input note\nLimit int `json:\"limit,omitempty\"`\n}\ntype Output struct {\nActive bool `description:\"Account status\"`\nCode int // Private output note\n}\n// Internal implementation note.\n// @description Find customer\n// @description Return status.\n// @depends extra\nfunc Handle(c sdk.Context,in Input)(Output,error){var out Output;return out,c.Call(\"customer\",in,&out)}"
	if e := os.WriteFile(toolFile("lookup"), []byte(src), 0644); e != nil {
		t.Fatal(e)
	}
	p, err := loadProject()
	if err != nil {
		t.Fatal(err)
	}
	p.Tools["lookup"] = toolSpec{Description: "Find customer\nReturn status.", Dependencies: []string{"customer", "extra"}}
	if err = saveProject(p); err != nil {
		t.Fatal(err)
	}
	cli("generate")
	m, e := readManifest()
	if e != nil {
		t.Fatal(e)
	}
	tool, e := m.Select("lookup")
	if e != nil {
		t.Fatal(e)
	}
	if tool.Description != "Find customer\nReturn status." || strings.Join(tool.Dependencies, ",") != "customer,extra" || !strings.Contains(string(tool.InputSchema), "Customer identifier") {
		t.Fatalf("unexpected metadata %+v", tool)
	}
	if !strings.Contains(string(tool.OutputSchema), "Account status") || strings.Contains(string(tool.InputSchema), "Private input note") || strings.Contains(string(tool.OutputSchema), "Private output note") {
		t.Fatalf("unexpected field descriptions: input=%s output=%s", tool.InputSchema, tool.OutputSchema)
	}
	if toolschema.Compile(tool.InputSchema).Err() != nil {
		t.Fatal("bad input schema")
	}
	cli("tool", "describe", "lookup")
	cli("tool", "remove", "lookup")
	b, e := os.ReadFile("internal/tools/_removed_lookup/handler.go")
	if e != nil || string(b) != src {
		t.Fatal("lost handler")
	}
	empty, _, e := generate()
	if e != nil || len(empty.Tools) != 0 {
		t.Fatal("stale tool", e)
	}
	if Run([]string{"init", "old"}) == nil {
		t.Fatal("unexpected root init")
	}
}

func TestNestedGenerationCheck(t *testing.T) {
	t.Chdir(t.TempDir())
	run := func(args ...string) error { return Run(append([]string{"composite-rest"}, args...)) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(run("initialize", "example.org/demo"))
	t.Chdir("demo")
	must(run("tool", "add", "lookup"))
	path, err := filepath.Abs(entry)
	must(err)
	t.Chdir(filepath.Dir(toolFile("lookup")))
	must(run("generate", "--check"))
	original, err := os.ReadFile(path)
	must(err)
	changed := string(original) + "// drift\n"
	must(os.WriteFile(path, []byte(changed), 0644))
	if run("generate", "--check") == nil {
		t.Fatal("accepted stale entry")
	}
	got, err := os.ReadFile(path)
	must(err)
	if string(got) != changed {
		t.Fatal("check modified entry")
	}
	must(run("generate"))
	must(run("generate", "--check"))
	must(os.WriteFile("broken.go", []byte("package lookup\nvar _ = undefinedName\n"), 0644))
	if run("generate", "--check") == nil {
		t.Fatal("accepted broken handler package")
	}
}
