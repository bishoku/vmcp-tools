package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/app"
	"github.com/spf13/cobra"
)

func TestReference(t *testing.T) {
	files := pages(app.NewRootCommand())
	if !maps.EqualFunc(files, pages(app.NewRootCommand()), bytes.Equal) {
		t.Fatal("non-deterministic reference")
	}
	for _, want := range []string{"## vmcp-tools composite-rest verify", "--non-interactive", "--require-tests", `(default "tinygo")`} {
		if !bytes.Contains(files["verification.md"], []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	root := app.NewRootCommand()
	root.AddCommand(&cobra.Command{Use: "future", Short: "A new public command"}, &cobra.Command{Use: "secret", Hidden: true})
	index := pages(root)["index.md"]
	if !bytes.Contains(index, []byte("## vmcp-tools future")) || bytes.Contains(index, []byte("vmcp-tools secret")) {
		t.Fatal("unexpected public commands")
	}
}

func TestCheckIsReadOnly(t *testing.T) {
	dir := t.TempDir()
	files := pages(app.NewRootCommand())
	if syncPages(dir, true, files) == nil {
		t.Fatal("missing files passed")
	}
	if err := syncPages(dir, false, files); err != nil {
		t.Fatal(err)
	}
	if err := syncPages(dir, true, files); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "testing.md")
	if err := os.WriteFile(path, []byte("stale"), 0644); err != nil {
		t.Fatal(err)
	}
	if syncPages(dir, true, files) == nil {
		t.Fatal("stale page passed")
	}
	if b, e := os.ReadFile(path); e != nil || string(b) != "stale" {
		t.Fatal("check wrote the file", e)
	}
}
