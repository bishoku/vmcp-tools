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
	var check, diff bool
	c := &cobra.Command{Use: "generate", Short: "Refresh Go sources and manifest", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		if diff {
			p, e := loadProject()
			if e != nil {
				return e
			}
			m, files, e := plan(p, true)
			if e != nil {
				return e
			}
			return printChanges(c, append(files, projectFile{"dist/plugin.json", pretty(m)}))
		}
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
	c.Flags().BoolVar(&diff, "diff", false, "preview file additions, updates and deletions")
	c.MarkFlagsMutuallyExclusive("check", "diff")
	return c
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
	var available []string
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
		for i, s := range group {
			s.source = fmt.Sprintf("%s[%d]", path, i)
			if owner != "" {
				if s.Tool != "" && s.Tool != owner {
					return fmt.Errorf("%s belongs to %s", path, owner)
				}
				s.Tool = owner
			}
			if file != "" && s.Tool == "" {
				s.Tool = tool
			}
			if tool != "" && tool != s.Tool {
				continue
			}
			available = append(available, s.Name)
			if filter == "" || s.Name == filter {
				cases = append(cases, s)
			}
		}
		return nil
	}
	result := func() ([]scenario, error) {
		if len(cases) == 0 && len(available) > 0 {
			return nil, fmt.Errorf("%w %q; available: %.500q", errUnknownScenario, filter, strings.Join(available, ", "))
		}
		return cases, nil
	}
	if file != "" || !managed() {
		if file == "" {
			file = "mock.json"
		}
		if err := read(file, ""); err != nil {
			return nil, err
		}
		return result()
	}
	p, err := loadProject()
	if err != nil {
		return nil, err
	}
	if tool != "" {
		if _, ok := p.Tools[tool]; !ok {
			return nil, fmt.Errorf("unknown tool %q", tool)
		}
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
	return result()
}
