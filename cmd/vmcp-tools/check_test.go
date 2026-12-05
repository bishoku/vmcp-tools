package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfile(t *testing.T) {
	for _, s := range []string{"var previousCustomer string", "func init(){}", "func f(){go f()}", "import _ \"unsafe\"", "//go:linkname f g\nfunc f()", "//go:wasmimport x y\nfunc f()"} {
		if checkFile("plugin.go", "package p\n"+s) == nil {
			t.Fatal(s)
		}
	}
	if err := checkFile("plugin.go", "package p\nconst limit=4\nfunc f(){var local int;_=local}"); err != nil {
		t.Fatal(err)
	}
}
func TestTargetGraph(t *testing.T) {
	d := t.TempDir()
	t.Chdir(d)
	t.Setenv("GOWORK", "off")
	if err := os.Mkdir("dep", 0755); err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string]string{"go.mod": "module example.org/p\ngo 1.27\n", "main.go": "package main\nimport _ \"example.org/p/dep\"\nfunc main(){}", "dep/state_wasip1.go": "package dep\nvar saved string", "dep/state_linux.go": "package dep\nvar ignored string"} {
		if err := os.WriteFile(filepath.Clean(path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkSource(); err == nil || !strings.Contains(err.Error(), "state_wasip1.go") {
		t.Fatal(err)
	}
	if err := os.WriteFile("dep/state_wasip1.go", []byte("package dep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := checkSource(); err != nil {
		t.Fatal(err)
	}
}
