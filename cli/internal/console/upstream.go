package console

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/bishoku/vmcp-tools/cli/internal/management"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func cmd(use, short string, n int, run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(n), RunE: run}
}

func Output(c *cobra.Command) {
	c.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		f, _ := cmd.Flags().GetString("output")
		if f != "" && f != "json" && f != "yaml" {
			return fmt.Errorf("unknown output %q", f)
		}
		return nil
	}
	c.PersistentFlags().StringP("output", "o", "", "json or yaml (default table for lists, JSON for details)")
}

func Print(c *cobra.Command, v any, rows ...[]string) error {
	f, _ := c.Flags().GetString("output")
	w := c.OutOrStdout()
	if f == "" && len(rows) > 0 {
		t := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		for _, row := range rows {
			for i, s := range row {
				q := strconv.Quote(s)
				row[i] = q[1 : len(q)-1]
			}
			fmt.Fprintln(t, strings.Join(row, "\t"))
		}
		return t.Flush()
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	switch f {
	case "", "json":
		b = append(b, '\n')
	case "yaml":
		var node yaml.Node
		if err = yaml.Unmarshal(b, &node); err != nil {
			return err
		}
		var block func(*yaml.Node)
		block = func(n *yaml.Node) {
			if n.Kind != yaml.ScalarNode {
				n.Style = 0
			}
			for _, child := range n.Content {
				block(child)
			}
		}
		block(&node)
		b, err = yaml.Marshal(&node)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown output %q", f)
	}
	_, err = w.Write(b)
	return err
}

func (o *Options) upstreams() *cobra.Command {
	group := &cobra.Command{Use: "upstream", Short: "Read the authorized upstream catalog"}
	Output(group)
	var kind, team, search, opSearch string
	list := cmd("list", "List visible upstreams across all pages", 0, func(c *cobra.Command, _ []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		all, err := client.List(c.Context())
		if err != nil {
			return err
		}
		items := []management.Upstream{}
		rows := [][]string{{"SLUG", "TYPE", "TEAM", "ENABLED", "TOOLS"}}
		for _, u := range all {
			if kind != "" && kind != u.Kind || team != "" && team != u.Team || !matches(search, u.Slug, u.Name) {
				continue
			}
			u.Rest = nil
			items = append(items, u)
			rows = append(rows, []string{u.Slug, u.Kind, u.Team, strconv.FormatBool(u.Enabled), strconv.Itoa(u.Count)})
		}
		return Print(c, items, rows...)
	})
	list.Flags().StringVar(&kind, "type", "", "filter by kind")
	list.Flags().StringVar(&team, "team", "", "filter by owner")
	list.Flags().StringVar(&search, "search", "", "match slug or name")
	get := cmd("get SLUG", "Show upstream metadata and REST definitions", 1, func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		u, err := client.Upstream(c.Context(), a[0])
		if err != nil {
			return err
		}
		return Print(c, u)
	})
	ops := cmd("operations SLUG", "List configured REST operations", 1, func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		u, err := client.Upstream(c.Context(), a[0])
		if err != nil {
			return err
		}
		if u.Rest == nil {
			return fmt.Errorf("no visible REST definition for %q", a[0])
		}
		items := []management.Operation{}
		rows := [][]string{{"NAME", "METHOD", "PATH", "ENABLED", "READ ONLY"}}
		for _, p := range u.Rest.Operations {
			if matches(opSearch, p.Name, p.Path, p.Description) {
				items = append(items, p)
				rows = append(rows, []string{p.Name, p.Method, p.Path, strconv.FormatBool(p.Enabled), strconv.FormatBool(p.ReadOnly)})
			}
		}
		return Print(c, items, rows...)
	})
	ops.Flags().StringVar(&opSearch, "search", "", "match operation, description or path")
	detail := cmd("operation SLUG NAME", "Show published tool schemas and REST definition when available", 2, func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		u, err := client.Upstream(c.Context(), a[0])
		if err != nil {
			return err
		}
		var op *management.Operation
		if u.Rest != nil {
			for i, p := range u.Rest.Operations {
				if p.Name == a[1] {
					op = &u.Rest.Operations[i]
					break
				}
			}
		}
		result := map[string]any{"operation": op}
		if op == nil || op.Enabled {
			t, err := client.Tool(c.Context(), a[0], a[1])
			if err != nil {
				return err
			}
			result["tool"] = t
		}
		return Print(c, result)
	})
	tools := cmd("tools SLUG", "Show cached tool schemas for any provider", 1, func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		ts, err := client.Tools(c.Context(), a[0])
		if err != nil {
			return err
		}
		return Print(c, ts)
	})
	group.AddCommand(list, get, ops, detail, tools)
	return group
}

func matches(query string, values ...string) bool {
	return strings.Contains(strings.ToLower(strings.Join(values, " ")), strings.ToLower(query))
}
