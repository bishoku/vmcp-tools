package console

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/schemafmt"
	"github.com/spf13/cobra"
)

func Compact(c *cobra.Command) bool {
	f, _ := c.Flags().GetString("output")
	return f == "" || f == "compact"
}
func Budget(c *cobra.Command) *int {
	return c.Flags().Int("max-bytes", 16384, "compact output byte budget (minimum 128)")
}
func Summary(c *cobra.Command, s string, max int) error {
	if max < 128 {
		return fmt.Errorf("--max-bytes must be at least 128")
	}
	_, err := fmt.Fprintln(c.OutOrStdout(), schemafmt.Limit(s, max-1))
	return err
}
func SchemaFlags(c *cobra.Command) *schemafmt.Options {
	o := new(schemafmt.Options)
	f := c.Flags()
	f.IntVar(&o.Depth, "depth", 3, "object levels to expand (0–64)")
	f.IntVar(&o.Limit, "max-bytes", 16384, "compact output byte budget (minimum 128)")
	f.BoolVar(&o.Descriptions, "descriptions", false, "include schema descriptions")
	f.StringVar(&o.Path, "output-path", "", "exact output path, e.g. issues[].fields")
	f.StringVar(&o.Find, "find-field", "", "match field names at any depth")
	f.BoolVar(&o.InputOnly, "input-only", false, "show only input")
	f.BoolVar(&o.OutputOnly, "output-only", false, "show only output")
	c.MarkFlagsMutuallyExclusive("input-only", "output-only")
	c.MarkFlagsMutuallyExclusive("input-only", "output-path")
	c.MarkFlagsMutuallyExclusive("find-field", "output-path")
	return o
}
func Signature(label string, in, out json.RawMessage) string {
	s, err := schemafmt.Format(in, out, schemafmt.Options{Depth: 2, Inline: true})
	if err != nil {
		return schemafmt.Text(label) + " (invalid schema)"
	}
	a, b, _ := strings.Cut(s, "\nOutput ")
	args := strings.TrimPrefix(a, "Input ")
	if strings.HasPrefix(args, "{") && strings.HasSuffix(args, "}") {
		args = args[1 : len(args)-1]
	}
	return schemafmt.Text(label) + "(" + args + ") -> " + b
}
func operationLine(p management.Operation) string {
	state := ""
	if !p.Enabled {
		state += " disabled"
	}
	if p.ReadOnly {
		state += " read-only"
	}
	return schemafmt.Text(p.Name + " " + p.Method + " " + p.Path + state)
}
func upstreamSummary(u management.Upstream) string {
	s := fmt.Sprintf("%s · %s · enabled=%t · tools=%d", schemafmt.Text(u.Slug), schemafmt.Text(u.Kind), u.Enabled, u.Count)
	if u.Team != "" {
		s += " · team=" + schemafmt.Text(u.Team)
	}
	if u.Name != "" && u.Name != u.Slug {
		s += "\n" + schemafmt.Text(u.Name)
	}
	if u.Description != "" {
		s += "\n" + schemafmt.Text(u.Description)
	}
	if u.Rest != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "%s\nOperations (%d)", s, len(u.Rest.Operations))
		for _, p := range u.Rest.Operations {
			b.WriteString("\n" + operationLine(p))
		}
		return b.String()
	}
	return s
}

// Disabled operations lack an effective tool. Show configured parameters
// separately from projected contracts and omit fixed, unexposed arguments.
func configured(p management.Operation) (json.RawMessage, error) {
	var params []struct {
		Name, In             string
		Required             bool
		ExposeToMcp          *bool
		DefaultValue, Schema json.RawMessage
	}
	if len(p.Parameters) > 0 {
		if err := json.Unmarshal(p.Parameters, &params); err != nil {
			return nil, err
		}
	}
	props := map[string]json.RawMessage{}
	var required []string
	for _, v := range params {
		if v.ExposeToMcp != nil && !*v.ExposeToMcp {
			continue
		}
		if len(v.DefaultValue) > 0 {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(v.Schema, &fields); err != nil {
				return nil, err
			}
			if fields == nil {
				fields = map[string]json.RawMessage{}
			}
			fields["default"] = v.DefaultValue
			raw, err := json.Marshal(fields)
			if err != nil {
				return nil, err
			}
			v.Schema = raw
		}
		props[v.Name] = v.Schema
		if (v.Required || v.In == "path") && len(v.DefaultValue) == 0 {
			required = append(required, v.Name)
		}
	}
	if len(p.Body) > 0 && string(p.Body) != "null" {
		var body struct {
			Type       json.RawMessage
			Properties map[string]json.RawMessage
			Required   []string
		}
		if err := json.Unmarshal(p.Body, &body); err != nil {
			return nil, err
		}
		if string(body.Type) == `"object"` {
			for k, v := range body.Properties {
				props[k] = v
			}
			required = append(required, body.Required...)
		} else {
			k := p.BodyArgument
			if k == "" {
				k = "body"
			}
			props[k] = p.Body
			required = append(required, k)
		}
	}
	return json.Marshal(map[string]any{"type": "object", "properties": props, "required": required})
}
func showOperation(c *cobra.Command, slug string, op *management.Operation, t *management.Tool, o schemafmt.Options) error {
	title := schemafmt.Text(slug) + "."
	if op != nil {
		title += operationLine(*op)
		if op.Description != "" {
			title += "\n" + schemafmt.Text(op.Description)
		}
	} else if t != nil {
		title += schemafmt.Text(t.Name)
	}
	var in, out json.RawMessage
	if t != nil {
		in, out = t.Input, t.Output
		title += "\nTool schema (for SDK fields use dependency inspect)"
	} else {
		var err error
		in, err = configured(*op)
		if err != nil {
			return err
		}
		out = op.Response
		title += "\nConfigured REST summary only (check body requirements and projection with -o json)"
	}
	s, err := schemafmt.Format(in, out, o)
	if err != nil {
		return err
	}
	return Summary(c, title+"\n"+s, o.Limit)
}
