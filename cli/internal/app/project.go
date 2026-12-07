package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/internal/dependency"
	"github.com/bishoku/vmcp-tools/internal/contract"
)

const defaultSDK = "v1.0.0"
const config = "vmcp.json"

type binding struct {
	Tools     []string             `json:"tools,omitempty"`
	Contract  *dependency.Contract `json:"contract,omitempty"`
	Upstream  string               `json:"upstream"`
	Operation string               `json:"operation"`
}
type project struct {
	Name     string             `json:"name"`
	Version  string             `json:"version"`
	Bindings map[string]binding `json:"bindings"`
}

var valid = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func ask(label string) (string, error) {
	fmt.Print(label + " > ")
	var s string
	_, err := fmt.Scanln(&s)
	return s, err
}

func pretty(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

func initialize(a []string) error {

	if len(a) == 0 {
		s, e := ask("Go module path")
		if e != nil {
			return e
		}
		a = []string{s}
	}
	name := filepath.Base(a[0])
	dir := name
	if len(a) == 2 {
		dir = a[1]
	}
	if !valid.MatchString(name) {
		return errors.New("invalid plugin name")
	}
	if e := os.Mkdir(dir, 0755); e != nil {
		return e
	}
	version := defaultSDK
	for _, args := range [][]string{{"mod", "init", a[0]}, {"mod", "edit", "-go=1.27.4", "-require=github.com/bishoku/vmcp-tools@" + version}} {
		c := exec.Command("go", args...)
		c.Dir = dir
		if e := command(c); e != nil {
			return e
		}
	}
	files := map[string][]byte{
		config:        pretty(project{name, "0.1.0", map[string]binding{}}),
		"main.go":     []byte("package main\n\n//go:generate vmcp-tools composite-rest generate\nfunc main() {}\n"),
		"mock.json":   []byte("[]\n"),
		entry:         []byte(header),
		"plugin.json": pretty(contract.Manifest{ABI: "c1", Name: name, Version: "0.1.0"}),
	}
	for file, b := range files {
		if e := os.WriteFile(filepath.Join(dir, file), b, 0644); e != nil {
			return e
		}
	}
	if err := installGuides(dir, false, io.Discard); err != nil {
		return fmt.Errorf("install agent guides (retry with composite-rest agents init): %w", err)
	}
	fmt.Printf("Created %s. Open AGENT.md for coding agent guidance. Inside the project run go mod tidy and vmcp-tools composite-rest tool add.\n", dir)
	return nil
}

func syncManaged() error {
	_, _, e := generate()
	return e
}

func toolFile(n string) string { return "tool_" + n + "_handler.go" }
func addTool(n string) error {
	if err := syncManaged(); err != nil {
		return err
	}
	file := toolFile(n)
	b, e := format.Source([]byte(fmt.Sprintf(toolStub, symbol(n))))
	if e != nil {
		return e
	}
	f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	e = errors.Join(e, f.Close())
	if e == nil {
		_, _, e = generate()
	}
	if e != nil {
		return errors.Join(e, os.Remove(file))
	}
	fmt.Println("Edit", file, "and fill in @description, then run vmcp-tools composite-rest generate")
	return nil
}

func describeTool(n string) error {
	m, p, e := generate()
	if e != nil {
		return e
	}
	t, e := m.Select(n)
	if e != nil {
		return e
	}

	bindings := map[string]any{}
	for _, d := range t.Dependencies {
		bindings[d] = nil
		if b, ok := p.Bindings[d]; ok {
			bindings[d] = b
		}
	}
	fmt.Print(string(pretty(struct {
		contract.Tool
		Bindings map[string]any `json:"bindings"`
	}{t, bindings})))
	return nil
}

func removeTool(n string) error {
	m, p, e := generate()
	if e != nil {
		return e
	}
	if _, e = m.Select(n); e != nil {
		return e
	}
	file := toolFile(n)
	backup := file + ".removed"
	if _, e := os.Lstat(backup); !os.IsNotExist(e) {
		return fmt.Errorf("move existing %s first", backup)
	}
	if e := os.Rename(file, backup); e != nil {
		return e
	}
	changed := false
	for key, b := range p.Bindings {
		if slices.Contains(b.Tools, n) {
			b.Tools = slices.DeleteFunc(b.Tools, func(t string) bool { return t == n })
			p.Bindings[key] = b
			changed = true
		}
	}
	if _, _, e := render(p, changed); e != nil {
		return errors.Join(e, os.Rename(backup, file))
	}
	fmt.Println("Archived", backup)
	return nil
}

func symbol(n string) string { return strings.NewReplacer("_", "_u", "-", "_h", ".", "_d").Replace(n) }

const toolStub = `package main
import ("errors";"github.com/bishoku/vmcp-tools/sdk")

type Input_%[1]s struct {
    // ID string ` + "`" + `json:"id" description:"Unique customer identifier"` + "`" + `
}

type Output_%[1]s struct {
    // Name string ` + "`" + `json:"name" description:"Customer display name"` + "`" + `
}

// Add public text after @description. Repeat the annotation for each line.
//
// @description
func handle_%[1]s(c sdk.Context,in Input_%[1]s)(Output_%[1]s,error){
 return Output_%[1]s{},errors.New("tool not implemented")
}
`
