package app

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/spf13/cobra"
)

var errStale = errors.New("generated files out of date")

func completeTools(c *cobra.Command)   { _ = c.RegisterFlagCompletionFunc("tool", completeTool) }
func structured(c *cobra.Command) bool { v, _ := c.Flags().GetString("output"); return v != "" }

type diagnostic struct {
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	Tool     string   `json:"tool,omitempty"`
	File     string   `json:"file,omitempty"`
	Path     string   `json:"path,omitempty"`
	HelpArgs []string `json:"helpArgs,omitempty"`
}
type inventoryTool struct {
	Name         string   `json:"name"`
	Directory    string   `json:"directory"`
	Dependencies []string `json:"dependencies"`
	Fixtures     []string `json:"fixtures"`
}
type inventory struct {
	SchemaVersion int               `json:"schemaVersion"`
	Name          string            `json:"name,omitempty"`
	Version       string            `json:"version,omitempty"`
	SDK           string            `json:"sdk,omitempty"`
	ABI           string            `json:"abi,omitempty"`
	Generated     string            `json:"generatedGo,omitempty"`
	Package       string            `json:"package,omitempty"`
	Tools         []inventoryTool   `json:"tools"`
	Bindings      map[string]string `json:"bindings,omitempty"`
	Diagnostics   []diagnostic      `json:"diagnostics"`
}

func inventoryCommand(status bool) *cobra.Command {
	c := &cobra.Command{Use: "list", Short: "List tools, packages and dependencies", Args: cobra.NoArgs}
	var tool string
	if status {
		c.Use = "status"
		c.Short = "Inspect local tools, contracts and generated files"
		c.Flags().StringVar(&tool, "tool", "", "focus on one tool (generation and package state remain project-wide)")
		completeTools(c)
	}
	console.Output(c)
	c.RunE = func(c *cobra.Command, _ []string) error {
		var r inventory
		err := r.collect(status, tool)
		if err != nil {
			r.Diagnostics = append(r.Diagnostics, diagnostic{Code: "INVENTORY_FAILED", Message: err.Error()})
		}
		if structured(c) {
			return errors.Join(err, console.Print(c, r))
		}
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		if status {
			fmt.Fprintf(w, "%s %s · SDK %s · ABI c1\n", r.Name, r.Version, r.SDK)
		}
		count := 0
		for _, t := range r.Tools {
			fmt.Fprintf(w, "%s  %s  %d dependencies  %s\n", t.Name, t.Directory, len(t.Dependencies), strings.Join(t.Dependencies, ", "))
			count += len(t.Fixtures)
			if tool != "" {
				for _, path := range t.Fixtures {
					fmt.Fprintln(w, path)
				}
			}
		}
		if status {
			for _, n := range slices.Sorted(maps.Keys(r.Bindings)) {
				fmt.Fprintf(w, "%s -> %s (pinned)\n", n, r.Bindings[n])
			}
			fmt.Fprintf(w, "Generated Go: %s\nFixture files: %d\nPackage: %s\n", r.Generated, count, r.Package)
			for _, d := range r.Diagnostics {
				fmt.Fprintln(w, d.Code, d.Message)
			}
			if tool != "" {
				fmt.Fprintln(w, "vmcp-tools composite-rest verify --tool", tool)
			}
		}
		return nil
	}
	return c
}

func (r *inventory) collect(status bool, tool string) error {
	r.SchemaVersion = 1
	r.Tools = []inventoryTool{}
	r.Diagnostics = []diagnostic{}
	p, err := loadProject()
	if err != nil {
		return err
	}
	r.Name = p.Name
	r.Version = p.Version
	if tool != "" {
		if _, ok := p.Tools[tool]; !ok {
			return fmt.Errorf("unknown tool %s", tool)
		}
	}
	r.Bindings = map[string]string{}
	for _, n := range slices.Sorted(maps.Keys(p.Tools)) {
		if tool != "" && n != tool {
			continue
		}
		deps := p.Tools[n].Dependencies
		files, e := filepath.Glob(filepath.Join(p.dir(n), "testdata", "*.json"))
		if e != nil {
			return e
		}
		r.Tools = append(r.Tools, inventoryTool{n, p.dir(n), append([]string{}, deps...), append([]string{}, files...)})
		for _, alias := range deps {
			if b, ok := p.Bindings[alias]; ok {
				r.Bindings[alias] = b.Upstream + "." + b.Operation
			}
		}
		if len(deps) == 0 {
			r.Diagnostics = append(r.Diagnostics, diagnostic{"TOOL_DEPENDENCY_REQUIRED", "Declare a logical dependency for " + n + " in vmcp.yaml or use dependency add", n, config, "tools." + n + ".dependencies", []string{"composite-rest", "dependency", "add", "--help"}})
		}
	}
	if !status {
		return nil
	}
	if tool == "" {
		for n, b := range p.Bindings {
			r.Bindings[n] = b.Upstream + "." + b.Operation
		}
	}
	mod, err := moduleInfo()
	if err != nil {
		return err
	}
	r.SDK = "missing"
	r.ABI = "c1"
	for _, req := range mod.Require {
		if req.Mod.Path == "github.com/bishoku/vmcp-tools" {
			r.SDK = req.Mod.Version
		}
	}
	r.Generated = "current"
	if e := current(p); e != nil {
		r.Generated = "unknown"
		d := diagnostic{Code: "ANALYSIS_FAILED", Message: e.Error()}
		if errors.Is(e, errStale) {
			r.Generated = "stale"
			d.Code = "GENERATED_STALE"
			d.HelpArgs = []string{"composite-rest", "generate"}
		}
		r.Diagnostics = append(r.Diagnostics, d)
	}
	r.Package = "present (freshness unchecked)"
	if _, e := os.Stat(artifact("plugin.vmcp")); os.IsNotExist(e) {
		r.Package = "missing"
	} else if e != nil {
		return e
	}
	return nil
}

func toolchain(compiler string) (map[string]string, error) {
	paths := map[string]string{}
	names := []string{"go"}
	switch compiler {
	case "tinygo":
		names = append(names, "tinygo", "wasm-opt")
	case "go":
	default:
		return nil, errors.New("compiler must be go or tinygo")
	}
	var problems []error
	for _, name := range names {
		path, err := exec.LookPath(name)
		paths[name] = path
		if err != nil {
			problems = append(problems, err)
		}
	}
	return paths, errors.Join(problems...)
}
func doctorCommand() *cobra.Command {
	c := &cobra.Command{Use: "doctor", Short: "Check local compiler paths and project SDK", Args: cobra.NoArgs}
	compiler := c.Flags().String("compiler", "tinygo", "tinygo or go")
	console.Output(c)
	c.RunE = func(c *cobra.Command, _ []string) error {
		paths, err := toolchain(*compiler)
		versions := map[string]string{}
		for _, name := range slices.Sorted(maps.Keys(paths)) {
			if paths[name] == "" {
				continue
			}
			arg := "version"
			if name == "wasm-opt" {
				arg = "--version"
			}
			cmd := exec.Command(paths[name], arg)
			cmd.Env = pluginEnvironment()
			out, e := cmd.Output()
			if e != nil {
				err = errors.Join(err, fmt.Errorf("%s: %w", name, e))
				continue
			}
			versions[name] = strings.TrimSpace(string(out))
		}
		result := map[string]any{"schemaVersion": 1, "compiler": *compiler, "paths": paths, "versions": versions}
		if managed() {
			var r inventory
			e := r.collect(true, "")
			if e == nil && r.SDK == "missing" {
				e = errors.New("SDK requirement missing in go.mod")
			}
			if e == nil && r.Generated == "unknown" {
				e = errors.New("project analysis failed")
			}
			err = errors.Join(err, e)
			result["project"] = r
		}
		if err != nil {
			result["error"] = err.Error()
		}
		result["ok"] = err == nil
		return errors.Join(err, console.Print(c, result))
	}
	return c
}
