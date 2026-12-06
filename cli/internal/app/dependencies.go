package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/internal/console"
	"github.com/bishoku/vmcp-tools/cli/internal/dependency"
	"github.com/bishoku/vmcp-tools/cli/internal/management"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/spf13/cobra"
)

type scope struct {
	team   string
	tenant bool
}

func (s scope) targets(ctx context.Context, client *management.Client) ([]management.Target, error) {
	if s.team != "" && s.tenant {
		return nil, errors.New("choose one owner scope")
	}
	if s.team != "" || s.tenant {
		return client.Targets(ctx, s.team)
	}
	// Discovery without publication rights uses visible REST definitions only.
	all, err := client.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []management.Target{}
	for _, u := range all {
		if u.Kind != "rest" || !u.Enabled {
			continue
		}
		if u.Rest == nil {
			continue
		}
		t := management.Target{Upstream: u.Slug}
		for _, op := range u.Rest.Operations {
			if candidate(op) {
				t.Operations = append(t.Operations, op.Name)
			}
		}
		if len(t.Operations) > 0 {
			out = append(out, t)
		}
	}
	return out, nil
}

func candidate(op management.Operation) bool { return op.Enabled && op.Method == "GET" && op.ReadOnly }

type catalog struct {
	client    *management.Client
	scope     scope
	targets   []management.Target
	providers map[string]management.Upstream
	tools     map[string][]management.Tool
}

func (d *catalog) resolve(ctx context.Context, b binding) (*dependency.Contract, error) {
	if d.scope.team != "" || d.scope.tenant {
		if d.targets == nil {
			ts, err := d.scope.targets(ctx, d.client)
			if err != nil {
				return nil, err
			}
			d.targets = ts
		}
		if !slices.ContainsFunc(d.targets, func(t management.Target) bool {
			return t.Upstream == b.Upstream && slices.Contains(t.Operations, b.Operation)
		}) {
			return nil, errors.New("target unavailable for this owner")
		}
	} else {
		if d.providers == nil {
			d.providers = map[string]management.Upstream{}
		}
		u, ok := d.providers[b.Upstream]
		if !ok {
			var err error
			u, err = d.client.Upstream(ctx, b.Upstream)
			if err != nil {
				return nil, err
			}
			d.providers[b.Upstream] = u
		}
		if !u.Enabled || u.Kind != "rest" || u.Rest == nil || !slices.ContainsFunc(u.Rest.Operations, func(p management.Operation) bool { return p.Name == b.Operation && candidate(p) }) {
			return nil, errors.New("expected a visible enabled read-only GET operation")
		}
	}
	if d.tools == nil {
		d.tools = map[string][]management.Tool{}
	}
	if _, ok := d.tools[b.Upstream]; !ok {
		ts, err := d.client.Tools(ctx, b.Upstream)
		if err != nil {
			return nil, err
		}
		d.tools[b.Upstream] = ts
	}
	for _, t := range d.tools[b.Upstream] {
		if t.Name == b.Operation {
			return dependency.FromTool(t.Input, t.Output)
		}
	}
	return nil, errors.New("missing operation in upstream tool catalog")
}

func loadProject() (project, error) {
	var p project
	b, err := os.ReadFile(config)
	if err != nil {
		return p, err
	}
	if err = contract.Decode(b, &p); err != nil {
		return p, err
	}
	if !valid.MatchString(p.Name) || p.Version == "" || p.Bindings == nil {
		return p, errors.New("invalid vmcp.json")
	}
	return p, nil
}

func bindingNames(p project) []string {
	names := []string{}
	for n := range p.Bindings {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func dependencyCommands(o *console.Options) *cobra.Command {
	group := &cobra.Command{Use: "dependency", Short: "Discover REST operations and manage offline contracts"}
	console.Output(group)
	var owner scope
	scoped := func(c *cobra.Command) {
		c.Flags().StringVar(&owner.team, "team", "", "check gateway targets for this owner team")
		c.Flags().BoolVar(&owner.tenant, "tenant", false, "check gateway targets for tenant ownership")
		group.AddCommand(c)
	}
	search := &cobra.Command{Use: "search [QUERY]", Short: "Find visible GET candidates (use --team or --tenant for gateway eligibility)", Args: cobra.MaximumNArgs(1), RunE: func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		ts, err := owner.targets(c.Context(), client)
		if err != nil {
			return err
		}
		rows := [][]string{{"UPSTREAM", "OPERATION"}}
		out := []management.Target{}
		for _, t := range ts {
			var ops []string
			for _, n := range t.Operations {
				if len(a) > 0 && !strings.Contains(strings.ToLower(t.Upstream+" "+n), strings.ToLower(a[0])) {
					continue
				}
				ops = append(ops, n)
				rows = append(rows, []string{t.Upstream, n})
			}
			if len(ops) > 0 {
				t.Operations = ops
				out = append(out, t)
			}
		}
		return console.Print(c, out, rows...)
	}}
	scoped(search)
	var upstream, operation string
	var tools []string
	add := &cobra.Command{Use: "add [NAME]", Short: "Pin an operation and declare it for one or more tools", Args: cobra.MaximumNArgs(1), RunE: func(c *cobra.Command, a []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}
		client, err := o.Client()
		if err != nil {
			return err
		}
		if len(a) == 0 {
			ts, err := owner.targets(c.Context(), client)
			if err != nil {
				return err
			}
			for _, t := range ts {
				fmt.Fprintf(c.ErrOrStderr(), "%s  %s\n", t.Upstream, strings.Join(t.Operations, ", "))
			}
			reader := bufio.NewScanner(c.InOrStdin())
			name, tool := "", ""
			for i, v := range []*string{&upstream, &operation, &name, &tool} {
				fmt.Fprint(c.ErrOrStderr(), []string{"Upstream > ", "Operation > ", "Dependency name > ", "Tool > "}[i])
				if !reader.Scan() {
					return errors.New("incomplete selection")
				}
				*v = strings.TrimSpace(reader.Text())
			}
			a = []string{name}
			tools = []string{tool}
		}
		n := a[0]
		if !valid.MatchString(n) || upstream == "" || operation == "" || len(tools) == 0 {
			return errors.New("provide a valid name, --upstream, --operation and --tool")
		}
		b, exists := p.Bindings[n]
		if exists && (b.Upstream != upstream || b.Operation != operation) {
			return errors.New("remove the existing binding before changing its target")
		}
		b.Upstream = upstream
		b.Operation = operation
		b.Tools = append(b.Tools, tools...)
		sort.Strings(b.Tools)
		b.Tools = slices.Compact(b.Tools)
		for _, tool := range b.Tools {
			if !valid.MatchString(tool) {
				return errors.New("invalid tool")
			}
			if _, err = os.Stat(toolFile(tool)); err != nil {
				return err
			}
		}
		d := catalog{client: client, scope: owner}
		remote, err := d.resolve(c.Context(), b)
		if err != nil {
			return err
		}
		if b.Contract != nil && remote.Hash != b.Contract.Hash {
			return errors.New("contract changed, review dependency diff and sync first")
		}
		b.Contract = remote
		p.Bindings[n] = b
		return saveProject(p)
	}}
	add.Flags().StringVar(&upstream, "upstream", "", "REST upstream slug")
	add.Flags().StringVar(&operation, "operation", "", "original operation name")
	add.Flags().StringSliceVar(&tools, "tool", nil, "local tool name (repeatable)")
	scoped(add)
	group.AddCommand(&cobra.Command{Use: "list", Short: "Show local bindings", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}
		rows := [][]string{{"NAME", "UPSTREAM", "OPERATION", "TOOLS", "PINNED"}}
		for _, n := range bindingNames(p) {
			b := p.Bindings[n]
			rows = append(rows, []string{n, b.Upstream, b.Operation, strings.Join(b.Tools, ","), fmt.Sprint(b.Contract != nil)})
		}
		return console.Print(c, p.Bindings, rows...)
	}},
		&cobra.Command{Use: "remove NAME", Short: "Remove a local binding and its generated helpers", Args: cobra.ExactArgs(1), RunE: func(c *cobra.Command, a []string) error {
			p, err := loadProject()
			if err != nil {
				return err
			}
			if _, ok := p.Bindings[a[0]]; !ok {
				return errors.New("unknown binding")
			}
			delete(p.Bindings, a[0])
			return saveProject(p)
		}},
		&cobra.Command{Use: "mock NAME", Short: "Print an editable mock batch entry", Args: cobra.ExactArgs(1), RunE: func(c *cobra.Command, a []string) error {
			p, err := loadProject()
			if err != nil {
				return err
			}
			pin := p.Bindings[a[0]].Contract
			if pin == nil {
				return errors.New("expected a pinned binding")
			}
			return console.Print(c, stub{Name: a[0], Args: pretty(dependency.Example(pin.Input)), Reply: pretty(dependency.Example(pin.Output))})
		}})
	for _, action := range []string{"diff", "sync"} {
		cmd := &cobra.Command{Use: action + " [NAME]", Args: cobra.MaximumNArgs(1), Short: map[string]string{"diff": "Report schema drift without writing files", "sync": "Replace selected pins with current catalog schemas"}[action], RunE: func(c *cobra.Command, a []string) error {
			p, err := loadProject()
			if err != nil {
				return err
			}
			client, err := o.Client()
			if err != nil {
				return err
			}
			d := catalog{client: client, scope: owner}
			names := bindingNames(p)
			if len(a) > 0 {
				names = a
			}
			report := map[string]any{}
			changed := false
			for _, n := range names {
				b, ok := p.Bindings[n]
				if !ok {
					return fmt.Errorf("unknown dependency %q", n)
				}
				next, err := d.resolve(c.Context(), b)
				if err != nil {
					return fmt.Errorf("%s: %w", n, err)
				}
				risks := []string{}
				changes := []string{"untracked"}
				if b.Contract != nil {
					changes = dependency.Changes(b.Contract, next)
					risks = dependency.Risks(b.Contract, next)
				}
				status := "unchanged"
				if len(changes) > 0 {
					status = "review"
					changed = true
				}
				if len(risks) > 0 {
					status = "potentially-breaking"
				}
				report[n] = map[string]any{"status": status, "risks": risks, "changes": changes, "remoteHash": next.Hash}
				b.Contract = next
				p.Bindings[n] = b
			}
			if action == "sync" {
				if err = saveProject(p); err != nil {
					return err
				}
			}
			if err = console.Print(c, report); err != nil {
				return err
			}
			check, _ := c.Flags().GetBool("check")
			if check && changed {
				return errors.New("dependency drift")
			}
			return nil
		}}
		if action == "diff" {
			cmd.Flags().Bool("check", false, "fail on drift")
		}
		scoped(cmd)
	}
	return group
}
