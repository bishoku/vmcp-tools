package app

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/schemafmt"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/spf13/cobra"
)

func projectRoot(start string) (string, error) {
	for dir := start; ; dir = filepath.Dir(dir) {
		for _, name := range []string{config, "vmcp.json", "go.mod"} {
			_, err := os.Stat(filepath.Join(dir, name))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return "", err
			}
			switch name {
			case config:
				return dir, nil
			case "vmcp.json":
				return "", errors.New("CLI v1 project detected. Follow cli/MIGRATION.md before using CLI v2")
			default:
				return start, nil
			}
		}
		if filepath.Dir(dir) == dir {
			return start, nil
		}
	}
}

// Resolve caller-relative arguments before entering the project and acquiring its lock.
func withinProject(group *cobra.Command) {
	for _, c := range group.Commands() {
		if c.HasSubCommands() {
			withinProject(c)
			continue
		}
		if c.RunE == nil || c.Name() == "initialize" || c.Name() == "search" || c.Name() == "show" {
			continue
		}
		action := c.RunE
		c.RunE = func(cmd *cobra.Command, args []string) (err error) {
			if cmd.Name() == "validate" && len(args) == 1 || cmd.Name() == "inspect" && len(args) == 2 {
				return action(cmd, args)
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root, err := projectRoot(cwd)
			if err != nil {
				return err
			}
			if root != cwd {
				for _, flag := range []string{"package", "fixtures"} {
					if cmd.Flags().Changed(flag) {
						v, _ := cmd.Flags().GetString(flag)
						if !filepath.IsAbs(v) {
							if err = cmd.Flags().Set(flag, filepath.Join(cwd, v)); err != nil {
								return err
							}
						}
					}
				}
				if err = os.Chdir(root); err != nil {
					return err
				}
				defer func() { err = errors.Join(err, os.Chdir(cwd)) }()
				if cmd.Parent().Name() == "composite-rest" && (cmd.Name() == "test" || cmd.Name() == "mock") && !cmd.Flags().Changed("tool") {
					p, e := loadProject()
					if e != nil {
						return e
					}
					rel, _ := filepath.Rel(root, cwd)
					for n := range p.Tools {
						if rel == p.dir(n) || strings.HasPrefix(rel, p.dir(n)+string(os.PathSeparator)) {
							if err = cmd.Flags().Set("tool", n); err != nil {
								return err
							}
						}
					}
				}
			}
			return action(cmd, args)
		}
	}
}

func generationCommand() *cobra.Command {
	var check bool
	c := &cobra.Command{Use: "generate", Short: "Refresh Go sources and manifest", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error {
		if !check {
			return syncManaged()
		}
		p, err := loadProject()
		if err != nil {
			return err
		}
		return current(p)
	}}
	c.Flags().BoolVar(&check, "check", false, "verify tracked Go sources without writing")
	return c
}
func statusCommand() *cobra.Command {
	return &cobra.Command{Use: "status", Short: "Inspect local tools, contracts and generated files", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		mod, err := moduleInfo()
		if err != nil {
			return err
		}
		sdk := "missing"
		for _, req := range mod.Require {
			if req.Mod.Path == "github.com/bishoku/vmcp-tools" {
				sdk = req.Mod.Version
			}
		}
		fmt.Fprintf(w, "%s %s · SDK %s · ABI c1\n", p.Name, p.Version, sdk)
		listTools(c, p)
		for _, n := range bindingNames(p) {
			b := p.Bindings[n]
			fmt.Fprintf(w, "%s -> %s.%s (pinned)\n", n, b.Upstream, b.Operation)
		}
		state := "current"
		if e := current(p); e != nil {
			state = e.Error()
		}
		count := 0
		for n := range p.Tools {
			files, e := filepath.Glob(filepath.Join(p.dir(n), "testdata", "*.json"))
			if e != nil {
				return e
			}
			count += len(files)
		}
		build := "missing"
		if _, e := os.Stat(artifact("plugin.vmcp")); e == nil {
			build = "present (freshness unchecked)"
		}
		fmt.Fprintf(w, "Generated Go: %s\nFixture files: %d\nPackage: %s\n", state, count, build)
		return nil
	}}
}
func listTools(c *cobra.Command, p project) {
	for _, n := range slices.Sorted(maps.Keys(p.Tools)) {
		deps := p.Tools[n].Dependencies
		fmt.Fprintf(c.OutOrStdout(), "%s  %s  %d dependencies  %s\n", n, p.dir(n), len(deps), strings.Join(deps, ", "))
	}
}
func describeCommand() *cobra.Command {
	c := &cobra.Command{Use: "describe NAME", Short: "Inspect public schemas and declared dependencies", Args: cobra.ExactArgs(1), ValidArgsFunction: completeTool, Annotations: map[string]string{"compact": "true"}}
	console.Output(c)
	opts := console.SchemaFlags(c)
	c.RunE = func(c *cobra.Command, a []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}
		m, _, err := plan(p, true)
		if err != nil {
			return err
		}
		t, err := m.Select(a[0])
		if err != nil {
			return err
		}
		if !console.Compact(c) {
			return console.Print(c, t)
		}
		s, err := schemafmt.Format(t.InputSchema, t.OutputSchema, *opts)
		if err != nil {
			return err
		}
		return console.Summary(c, fmt.Sprintf("%s · %s\nDependencies: %s\n%s", t.Name, schemafmt.Text(t.Description), strings.Join(t.Dependencies, ", "), s), opts.Limit)
	}
	return c
}

func scenarios(file, tool, filter string) ([]scenario, error) {
	var cases []scenario
	read := func(path, owner string) error {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var group []scenario
		if bytes.HasPrefix(bytes.TrimSpace(b), []byte("{")) {
			group = make([]scenario, 1)
			err = contract.Decode(b, &group[0])
		} else {
			err = contract.Decode(b, &group)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, s := range group {
			if owner != "" {
				if s.Tool != "" && s.Tool != owner {
					return fmt.Errorf("%s belongs to %s", path, owner)
				}
				s.Tool = owner
			}
			if file != "" && s.Tool == "" {
				s.Tool = tool
			}
			if (tool == "" || tool == s.Tool) && (filter == "" || s.Name == filter) {
				cases = append(cases, s)
			}
		}
		return nil
	}
	if file != "" || !managed() {
		if file == "" {
			file = "mock.json"
		}
		err := read(file, "")
		return cases, err
	}
	p, err := loadProject()
	if err != nil {
		return nil, err
	}
	for _, n := range slices.Sorted(maps.Keys(p.Tools)) {
		if tool != "" && tool != n {
			continue
		}
		paths, err := filepath.Glob(filepath.Join(p.dir(n), "testdata", "*.json"))
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			if err = read(path, n); err != nil {
				return nil, err
			}
		}
	}
	return cases, nil
}
