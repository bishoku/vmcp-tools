package console

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/schemafmt"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func cmd(use, short string, n int, run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(n), RunE: run}
}

func Output(c *cobra.Command) {
	c.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		f, _ := cmd.Flags().GetString("output")
		if cmd.Flags().Lookup("max-bytes") != nil {
			n, _ := cmd.Flags().GetInt("max-bytes")
			if n < 128 {
				return fmt.Errorf("--max-bytes must be at least 128")
			}
		}
		if f == "compact" && cmd.Annotations["compact"] != "true" {
			return fmt.Errorf("compact output is unavailable for this command")
		}
		if f == "json" || f == "yaml" {
			for _, k := range []string{"depth", "max-bytes", "descriptions", "input-only", "output-only", "output-path", "find-field", "signatures"} {
				if cmd.Flags().Changed(k) {
					return fmt.Errorf("--%s requires compact output", k)
				}
			}
		}
		if f != "" && f != "compact" && f != "json" && f != "yaml" {
			return fmt.Errorf("unknown output %q", f)
		}
		return nil
	}
	help := "json or yaml"
	if c.Name() == "upstream" || c.Name() == "dependency" {
		help += ", or compact (default for discovery)"
	}
	c.PersistentFlags().StringP("output", "o", "", help)
}

func Print(c *cobra.Command, v any, rows ...[]string) error {
	f, _ := c.Flags().GetString("output")
	w := c.OutOrStdout()
	if (f == "" || f == "compact") && len(rows) > 0 {
		var buf strings.Builder
		bounded := c.Flags().Lookup("max-bytes") != nil
		dest := w
		if bounded {
			dest = &buf
		}
		t := tabwriter.NewWriter(dest, 0, 4, 2, ' ', 0)
		for _, row := range rows {
			for i, s := range row {
				q := strconv.Quote(s)
				row[i] = q[1 : len(q)-1]
			}
			fmt.Fprintln(t, strings.Join(row, "\t"))
		}
		if err := t.Flush(); err != nil {
			return err
		}
		if bounded {
			n, _ := c.Flags().GetInt("max-bytes")
			return Summary(c, strings.TrimSuffix(buf.String(), "\n"), n)
		}
		return nil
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
	Budget(list)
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
		if Compact(c) {
			n, _ := c.Flags().GetInt("max-bytes")
			return Summary(c, upstreamSummary(u), n)
		}
		return Print(c, u)
	})
	Budget(get)
	var signatures bool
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
		if signatures {
			var lines []string
			byName := map[string]management.Tool{}
			for _, op := range items {
				if op.Enabled {
					ts, e := client.Tools(c.Context(), a[0])
					if e != nil {
						return e
					}
					for _, t := range ts {
						byName[t.Name] = t
					}
					break
				}
			}
			for _, op := range items {
				if t, ok := byName[op.Name]; ok && op.Enabled {
					lines = append(lines, Signature(t.Name, t.Input, t.Output))
				} else {
					lines = append(lines, operationLine(op)+" (tool schema unavailable)")
				}
			}
			n, _ := c.Flags().GetInt("max-bytes")
			return Summary(c, strings.Join(lines, "\n"), n)
		}
		return Print(c, items, rows...)
	})
	Budget(ops)
	ops.Flags().BoolVar(&signatures, "signatures", false, "show tool input and output summaries")
	ops.Flags().StringVar(&opSearch, "search", "", "match operation, description or path")
	var detailOptions *schemafmt.Options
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
			if Compact(c) {
				return showOperation(c, a[0], op, &t, *detailOptions)
			}
			result["tool"] = t
		}
		if Compact(c) {
			return showOperation(c, a[0], op, nil, *detailOptions)
		}
		return Print(c, result)
	})
	detailOptions = SchemaFlags(detail)
	tools := cmd("tools SLUG", "Show cached tool schemas for any provider", 1, func(c *cobra.Command, a []string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		ts, err := client.Tools(c.Context(), a[0])
		if err != nil {
			return err
		}
		if Compact(c) {
			var lines []string
			for _, t := range ts {
				lines = append(lines, Signature(t.Name, t.Input, t.Output))
			}
			n, _ := c.Flags().GetInt("max-bytes")
			return Summary(c, strings.Join(lines, "\n"), n)
		}
		return Print(c, ts)
	})
	Budget(tools)
	for _, c := range []*cobra.Command{list, get, ops, detail, tools} {
		c.Annotations = map[string]string{"compact": "true"}
	}
	group.AddCommand(list, get, ops, detail, tools)
	return group
}

func matches(query string, values ...string) bool {
	return strings.Contains(strings.ToLower(strings.Join(values, " ")), strings.ToLower(query))
}
