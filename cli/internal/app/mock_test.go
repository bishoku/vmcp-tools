package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMockJSON(t *testing.T) {
	if !sameJSON([]byte(`{"a":1,"b":null}`), []byte(`{"b":null,"a":1}`)) || sameJSON([]byte("9007199254740993"), []byte("9007199254740992")) {
		t.Fatal("JSON comparison lost precision or depended on key order")
	}
}

func TestMockCompiler(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := fixtureCommand([]string{"mock"}); err == nil || !strings.Contains(err.Error(), "TinyGo") {
		t.Fatalf("default compiler: %v", err)
	}
	for _, c := range []string{"go", "tinygo"} {
		if err := fixtureCommand([]string{"mock", "--compiler", c, "--package", "p"}); err == nil || !strings.Contains(err.Error(), "cannot select") {
			t.Fatal(err)
		}
	}
}

func TestCompiledMock(t *testing.T) {
	if os.Getenv("VMCP_TEST_TINYGO") != "1" {
		t.Skip("set VMCP_TEST_TINYGO=1")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "plugin")
	if err := os.CopyFS(dir, os.DirFS("testdata/reactor")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(name, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", []byte("module example.org/plugin\ngo 1.27.0\nrequire github.com/bishoku/vmcp-tools v0.0.0\nreplace github.com/bishoku/vmcp-tools => "+root+"\n"))
	must := func(args ...string) {
		t.Helper()
		if err := fixtureCommand(args); err != nil {
			t.Fatal(err)
		}
	}
	if err := command(exec.Command("go", "mod", "tidy")); err != nil {
		t.Fatal(err)
	}
	must("build")
	must("mock", "--package", "plugin.vmcp")
	entry, err := os.ReadFile("entry_wasip1.go")
	if err != nil {
		t.Fatal(err)
	}
	// Exercise real TinyGo WASI imports through the checked build, including
	// a wait during the disposable probe and each pooled reset.
	timed := strings.Replace(string(entry), "import ", "import (\n\"crypto/rand\"\n\"time\"\n)\nimport ", 1)
	timed = strings.Replace(timed, "return sdk.Reset()", `var nonce [16]byte
 if _,err:=rand.Read(nonce[:]);err!=nil || nonce==[16]byte{} {return 1}
 start:=time.Now()
 if start.Unix()<1700000000{return 2}
 time.Sleep(2*time.Millisecond)
 if time.Since(start)<time.Millisecond{return 3}
 return sdk.Reset()`, 1)
	write("entry_wasip1.go", []byte(timed))
	must("mock")
	write("entry_wasip1.go", append(append([]byte{}, entry...), []byte("\nvar previousCustomer string\n")...))
	for _, cmd := range []string{"build", "mock"} {
		if err := fixtureCommand([]string{cmd}); err == nil || !strings.Contains(err.Error(), "rejects package variables") {
			t.Fatalf("%s skipped source check: %v", cmd, err)
		}
	}
	// A package can claim the unsigned profile even if its source would fail
	// the check. Compile a stateful fixture directly to exercise repeated reset.
	pkgWithState, err := readArtifact("plugin.vmcp")
	if err != nil {
		t.Fatal(err)
	}
	stateful := strings.Replace(string(entry), "return sdk.Reset()", "resetCount++; if resetCount > 1 { return 1 }; return sdk.Reset()", 1)
	write("entry_wasip1.go", []byte(stateful+"\nvar resetCount uint32\n"))
	if err := command(guestCommand("tinygo", "build", "-no-debug", "-o", "stateful.wasm", ".")); err != nil {
		t.Fatal(err)
	}
	pkgWithState.WASM, err = os.ReadFile("stateful.wasm")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(pkgWithState)
	if err != nil {
		t.Fatal(err)
	}
	write("stateful.vmcp", raw)
	if err := fixtureCommand([]string{"mock", "--package", "stateful.vmcp"}); err == nil || !strings.Contains(err.Error(), "scenario 2: reset failed") {
		t.Fatalf("expected reuse and failed reset, got %v", err)
	}
	broken := strings.Replace(string(entry), "return sdk.Reset()", "return 1", 1)
	write("entry_wasip1.go", []byte(broken))
	if err := fixtureCommand([]string{"mock"}); err == nil || !strings.Contains(err.Error(), "startup probe: reset failed") {
		t.Fatalf("expected reset probe failure, got %v", err)
	}
	missing := strings.ReplaceAll(string(entry), "vmcp_reset", "nope_reset")
	write("entry_wasip1.go", []byte(missing))
	if err := fixtureCommand([]string{"build"}); err == nil || !strings.Contains(err.Error(), "vmcp_reset") {
		t.Fatalf("missing reset accepted: %v", err)
	}
	write("entry_wasip1.go", entry)
	write("broken.go", []byte("//go:build tinygo\n\npackage main\nvar _ = tinyGoOnlyCompileError\n"))
	if err := fixtureCommand([]string{"mock"}); err == nil {
		t.Fatal("stale package hid TinyGo compile error")
	}
	t.Setenv("PATH", t.TempDir())
	must("mock", "--package", "plugin.vmcp")
	// Keep guest code and expected values unchanged. Only the per-tool contract
	// should reject this otherwise successful fixture.
	pkg, err := readArtifact("plugin.vmcp")
	if err != nil {
		t.Fatal(err)
	}
	pkg.Manifest.Tools[1].OutputSchema = json.RawMessage(`{"type":"object","required":["result"],"properties":{"result":{"type":"integer"}}}`)
	bad, err := json.Marshal(pkg)
	if err != nil {
		t.Fatal(err)
	}
	write("wrong-schema.vmcp", bad)
	if err := fixtureCommand([]string{"mock", "--package", "wrong-schema.vmcp"}); err == nil || !strings.Contains(err.Error(), "violates tool.outputSchema") {
		t.Fatalf("output contract: %v", err)
	}
	for _, tc := range []string{"no tool", "unknown tool", "invalid input", "sibling dependency", "wrong args", "missing", "extra", "wrong result", "undeclared"} {
		b, err := os.ReadFile("mock.json")
		if err != nil {
			t.Fatal(err)
		}
		var cases []scenario
		if err = json.Unmarshal(b, &cases); err != nil {
			t.Fatal(err)
		}
		s := &cases[0]
		switch tc {
		case "no tool":
			s.Tool = ""
		case "unknown tool":
			s.Tool = "missing"
		case "invalid input":
			s.Input = json.RawMessage(`{}`)
		case "sibling dependency":
			cases[2].Batches[0][0].Name = "risk"
		case "wrong args":
			s.Batches[0][0].Args = json.RawMessage("{}")
		case "missing":
			s.Batches = s.Batches[:1]
		case "extra":
			s.Batches = append(s.Batches, s.Batches[0])
		case "wrong result":
			s.Want = json.RawMessage("null")
		case "undeclared":
			s.Batches[0][0].Name = "unknown"
		}
		b, err = json.Marshal(cases)
		if err != nil {
			t.Fatal(err)
		}
		write("bad.json", b)
		if err := fixtureCommand([]string{"mock", "--package", "plugin.vmcp", "--fixtures", "bad.json"}); err == nil {
			t.Errorf("accepted %s", tc)
		}
	}
}

// These tests deliberately corrupt exports. Keep the fixture unchanged.
func fixtureCommand(args []string) error {
	return execute(append([]string{"composite-rest"}, args...), func() error { return nil })
}
