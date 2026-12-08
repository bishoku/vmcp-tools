package app

import (
	"fmt"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/schemafmt"
	"github.com/spf13/cobra"
)

func inspectDependency(o *console.Options, owner *scope) *cobra.Command {
	c := &cobra.Command{Use: "inspect ALIAS | UPSTREAM OPERATION", Short: "Inspect a pinned dependency offline or a live projected SDK contract", Args: cobra.RangeArgs(1, 2), Annotations: map[string]string{"compact": "true"}}
	opts := console.SchemaFlags(c)
	c.RunE = func(c *cobra.Command, a []string) error {
		var contract *dependency.Contract
		var label, status string
		if len(a) == 1 {
			if owner.scoped() {
				return fmt.Errorf("owner checks require UPSTREAM OPERATION")
			}
			p, err := loadProject()
			if err != nil {
				return err
			}
			b, ok := p.Bindings[a[0]]
			if !ok || b.Contract == nil {
				return fmt.Errorf("no pinned contract for %q", a[0])
			}
			contract = b.Contract
			label = a[0] + " (" + b.Upstream + "." + b.Operation + ")"
			status = "pinned locally"
		} else {
			client, err := o.Client()
			if err != nil {
				return err
			}
			d := catalog{client: client, scope: *owner}
			contract, err = d.resolve(c.Context(), binding{Upstream: a[0], Operation: a[1]})
			if err != nil {
				return err
			}
			label = strings.Join(a, ".")
			status = "candidate, owner policy unchecked"
			if owner.scoped() {
				status = "allowed for selected owner"
			}
		}
		if !console.Compact(c) {
			return console.Print(c, map[string]any{"source": label, "status": status, "contract": contract})
		}
		s, err := schemafmt.Format(contract.Input, contract.Output, *opts)
		if err != nil {
			return err
		}
		return console.Summary(c, schemafmt.Text(label)+" · "+status+"\n"+s, opts.Limit)
	}
	return c
}

func dependencySignatures(c *cobra.Command, client *management.Client, targets []management.Target, limit int, scoped bool) error {
	var lines strings.Builder
	if !scoped {
		lines.WriteString("Candidates (owner policy unchecked)\n")
	}
	for _, t := range targets {
		if lines.Len() >= limit {
			lines.WriteString("…")
			break
		}
		tools, err := client.Tools(c.Context(), t.Upstream)
		if err != nil {
			return err
		}
		byName := map[string]management.Tool{}
		for _, tool := range tools {
			byName[tool.Name] = tool
		}
		for _, n := range t.Operations {
			if lines.Len() >= limit {
				lines.WriteString("…")
				break
			}
			label := t.Upstream + "." + n
			tool, ok := byName[n]
			if !ok {
				fmt.Fprintln(&lines, schemafmt.Text(label)+" (schema unavailable)")
				continue
			}
			contract, err := dependency.FromTool(tool.Input, tool.Output)
			if err != nil {
				fmt.Fprintln(&lines, schemafmt.Text(label)+" (projection unavailable)")
				continue
			}
			fmt.Fprintln(&lines, console.Signature(label, contract.Input, contract.Output))
		}
	}
	return console.Summary(c, strings.TrimSuffix(lines.String(), "\n"), limit)
}
