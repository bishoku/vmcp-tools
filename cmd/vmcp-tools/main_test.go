package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInit(t *testing.T) {
	d := filepath.Join(t.TempDir(), "example")
	if err := run([]string{"init", d}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", "plugin.json", "entry_wasip1.go", "main.go", "main_test.go"} {
		if _, err := os.Stat(filepath.Join(d, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := initProject(d); err == nil {
		t.Fatal("overwrote existing directory")
	}
}
func TestInvalidPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.vmcp")
	for _, data := range []string{`{}`, `{}{}`, `{"unknown":true}`, `{"manifest":{"abi":"c0","name":"x","version":"1","dependencies":["a"]},"wasm":"AAAA"}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"validate", path}); err == nil {
			t.Fatal("accepted", data)
		}
	}
}
