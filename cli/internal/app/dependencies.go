package app

import (
	"context"
	"errors"
	"fmt"

	"slices"
	"sort"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"

	"github.com/spf13/cobra"
)

type scope struct {
	team   string
	tenant bool
}

type catalog struct {
	client    *management.Client
	scope     scope
	targets   []management.Target
	providers map[string]management.Upstream
	tools     map[string][]management.Tool
}

func (d *catalog) resolve(ctx context.Context, b binding) (*dependency.Contract, error) {
	if d.scope.scoped() {
		if d.targets == nil {
			ts, err := d.scope.discover(ctx, d.client)
			if err != nil {
				return nil, err
			}
			d.targets = ts.targets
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
		switch {
		case u.Kind != "rest":
			return nil, errors.New("expected a REST upstream")
		case !u.Enabled:
			return nil, errors.New("upstream disabled")
		case u.Rest == nil:
			return nil, errors.New("REST definition unavailable")
		}
		i := slices.IndexFunc(u.Rest.Operations, func(op management.Operation) bool { return op.Name == b.Operation })
		if i < 0 {
			return nil, errors.New("operation missing from REST definition")
		}
		if why := exclusion(u.Rest.Operations[i]); why != "" {
			return nil, errors.New(why)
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
	scoped(inspectDependency(o, &owner))
	var explain, signatures bool
	var filters []string
	var limit *int
	search := &cobra.Command{Use: "search [QUERY]", Short: "Find visible GET candidates (use --team or --tenant for gateway eligibility)", Args: cobra.MaximumNArgs(1), RunE: func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		d, err := owner.discover(c.Context(), client)
		if err != nil {
			return err
		}
		query := strings.Join(a, " ")
		if len(filters) > 0 {
			d.targets = slices.DeleteFunc(d.targets, func(t management.Target) bool { return !slices.Contains(filters, t.Upstream) })
		}
		if explain {
			return d.print(c, client, query)
		}
		rows := [][]string{{"UPSTREAM", "OPERATION"}}
		out := []management.Target{}
		for _, t := range d.targets {
			var ops []string
			for _, n := range t.Operations {
				if !matchesTarget(t.Upstream, n, query) {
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
		if len(out) == 0 && console.Compact(c) {
			fmt.Fprintln(c.ErrOrStderr(), "No matching candidates. Repeat this search with --explain to see exclusions.")
		}
		if signatures {
			return dependencySignatures(c, client, out, *limit, owner.scoped())
		}
		return console.Print(c, out, rows...)
	}}
	search.Flags().BoolVar(&explain, "explain", false, "show visible REST operations and explain exclusions (use --team or --tenant for gateway eligibility)")
	search.Annotations = map[string]string{"compact": "true"}
	search.Flags().StringSliceVar(&filters, "upstream", nil, "restrict to comma-separated upstream slugs")
	search.Flags().BoolVar(&signatures, "signatures", false, "show projected SDK signatures")
	limit = console.Budget(search)
	search.MarkFlagsMutuallyExclusive("signatures", "explain")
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
		d := catalog{client: client, scope: owner}
		var picks []pick
		selectedTools := tools
		if len(a) == 0 {
			picks, selectedTools, err = selectDependencies(c, &d, p, tools, upstream, operation)
			if err != nil {
				return err
			}
		} else {
			picks = []pick{{name: a[0], upstream: upstream, operation: operation}}
		}
		return addDependencies(c, &d, p, picks, selectedTools)
	}}
	add.Flags().StringVar(&upstream, "upstream", "", "REST upstream slug")
	add.Flags().StringVar(&operation, "operation", "", "original operation name")
	add.Flags().StringSliceVar(&tools, "tool", nil, "local tool name (repeatable)")
	scoped(add)
	group.AddCommand(&cobra.Command{Use: "list", Annotations: map[string]string{"compact": "true"}, Short: "Show local bindings", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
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
			if len(p.Bindings[a[0]].Tools) > 0 {
				return fmt.Errorf("dependency used by %v. Remove its tool mappings first", p.Bindings[a[0]].Tools)
			}

			delete(p.Bindings, a[0])
			return removeBinding(p, a[0])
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
			expect, _ := c.Flags().GetString("expect-hash")
			if c.Flags().Changed("expect-hash") && (len(a) != 1 || expect == "") {
				return errors.New("--expect-hash requires one alias and a non-empty hash")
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
				if expect != "" && next.Hash != expect {
					return fmt.Errorf("%s: remote hash changed, review dependency diff", n)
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
				report[n] = map[string]any{"status": status, "risks": risks, "changes": changes, "remoteHash": next.Hash, "tools": append([]string{}, b.Tools...)}
				b.Contract = next
				p.Bindings[n] = b
			}
			if action == "sync" {
				if preview, _ := c.Flags().GetBool("dry-run"); preview {
					files, e := persistencePlan(p, nil)
					if e != nil {
						return e
					}
					changes, e := previewFiles(files)
					if e != nil {
						return e
					}
					return console.Print(c, map[string]any{"dependencies": report, "files": changes})
				}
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
		} else {
			cmd.Flags().Bool("dry-run", false, "preview file changes without updating pins")
			cmd.Flags().String("expect-hash", "", "require the reviewed remoteHash for one alias")
		}
		scoped(cmd)
	}
	return group
}
