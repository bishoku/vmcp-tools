package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/bishoku/vmcp-tools/internal/toolschema"
	"github.com/spf13/cobra"
)

func completeScenarios(c *cobra.Command, _ []string, prefix string) ([]string, cobra.ShellCompDirective) {
	cwd, _ := os.Getwd()
	root, err := projectRoot(cwd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	tool, _ := c.Flags().GetString("tool")
	file, _ := c.Flags().GetString("fixtures")
	if file != "" && !filepath.IsAbs(file) {
		file = filepath.Join(cwd, file)
	}
	if os.Chdir(root) != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	defer os.Chdir(cwd)
	cases, _ := scenarios(file, tool, "")
	var names []string
	for _, s := range cases {
		if strings.HasPrefix(s.Name, prefix) && !strings.ContainsAny(s.Name, "\r\n\t") {
			names = append(names, s.Name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), cobra.ShellCompDirectiveNoFileComp
}

var errUnknownScenario = errors.New("unknown scenario")

type fixtureSummary struct {
	Tool   string `json:"tool"`
	Name   string `json:"name"`
	Source string `json:"source"`
}

func inspectCases(c *cobra.Command, file, tool, filter string, lint bool) (err error) {
	summaries := []fixtureSummary{}
	diagnostics := []diagnostic{}
	code := "FIXTURE_READ_FAILED"
	if structured(c) {
		defer func() {
			if err != nil && len(diagnostics) == 0 {
				diagnostics = append(diagnostics, diagnostic{Code: code, Message: err.Error(), Tool: tool, File: file})
			}
			err = errors.Join(err, console.Print(c, map[string]any{"schemaVersion": 1, "scenarios": summaries, "diagnostics": diagnostics}))
		}()
	}
	cases, err := scenarios(file, tool, filter)
	if errors.Is(err, errUnknownScenario) {
		code = "SCENARIO_UNKNOWN"
	}
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		code = "FIXTURE_MISSING"
		return errors.New("no mock scenarios")
	}
	code = "ANALYSIS_FAILED"
	var p project
	var m contract.Manifest
	if lint {
		p, err = loadProject()
		if err != nil {
			return err
		}
		m, _, err = plan(p, true)
		if err != nil {
			return err
		}
	}
	var problems []error
	for _, s := range cases {
		summaries = append(summaries, fixtureSummary{s.Tool, s.Name, s.source})
		if lint {
			entry, e := m.Select(s.Tool)
			if e == nil {
				e = s.lint(entry, p, c)
			}
			if e != nil {
				diagnostics = append(diagnostics, diagnostic{Code: "FIXTURE_INVALID", Tool: s.Tool, File: s.source, Message: e.Error()})
				problems = append(problems, fmt.Errorf("%s %s %q: %w", s.source, s.Tool, s.Name, e))
				continue
			}
		}
		if !structured(c) {
			fmt.Fprintf(c.OutOrStdout(), "%s %q %s\n", s.Tool, s.Name, s.source)
		}
	}
	return errors.Join(problems...)
}

func (s scenario) lint(entry contract.Tool, p project, c *cobra.Command) error {
	if err := s.validate(entry); err != nil {
		return err
	}
	t := toolschema.PluginTool(entry)
	if err := t.ValidateOutput(s.Want); err != nil {
		return fmt.Errorf("want: %w", err)
	}
	for i, batch := range s.Batches {
		if len(batch) == 0 {
			return fmt.Errorf("batch %d is empty", i+1)
		}
		for j, call := range batch {
			pin := p.Bindings[call.Name].Contract
			if pin == nil {
				fmt.Fprintf(c.ErrOrStderr(), "%s: %s has no pinned schema; args and reply unchecked\n", s.source, call.Name)
				continue
			}
			if err := toolschema.Compile(pin.Input).Validate(call.Args); err != nil {
				return fmt.Errorf("batch %d call %d %s args: %w", i+1, j+1, call.Name, err)
			}
			if err := validateReply(pin.Output, call.Reply); err != nil {
				return fmt.Errorf("batch %d call %d %s reply: %w", i+1, j+1, call.Name, err)
			}
		}
	}
	return nil
}

// Pins hold the inner result. Keep object schemas at their original root
// for local references. Other JSON values need the MCP result envelope
// because toolschema.Compile requires a top-level object.
func validateReply(output, reply json.RawMessage) error {
	var root struct{ Type string }
	if json.Unmarshal(output, &root) == nil && root.Type == "object" {
		return toolschema.Compile(output).Validate(reply)
	}
	wrapped, err := json.Marshal(object(schema{"result": output}, []string{"result"}))
	if err != nil {
		return err
	}
	tool := toolschema.PluginTool{OutputSchema: wrapped}
	return tool.ValidateOutput(reply)
}

// Find the first differing JSON pointer without converting integer IDs to floats.
func jsonDifference(want, got json.RawMessage) string {
	x, _ := dependency.Decode(want)
	y, _ := dependency.Decode(got)
	path, a, b := firstDifference("", x, y)
	return fmt.Sprintf("%.200s: expected %.160s, got %.160s", path, compactValue(a), compactValue(b))
}

type absent struct{}

func compactValue(v any) string {
	if _, ok := v.(absent); ok {
		return "<missing>"
	}
	b, _ := json.Marshal(v)
	return string(b)
}
func firstDifference(path string, x, y any) (string, any, any) {
	switch a := x.(type) {
	case map[string]any:
		if b, ok := y.(map[string]any); ok {
			keys := append(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b))...)
			slices.Sort(keys)
			for _, k := range slices.Compact(keys) {
				left, l := a[k]
				right, r := b[k]
				if !l {
					left = absent{}
				}
				if !r {
					right = absent{}
				}
				if !reflect.DeepEqual(left, right) {
					return firstDifference(path+"/"+strings.NewReplacer("~", "~0", "/", "~1").Replace(k), left, right)
				}
			}
		}
	case []any:
		if b, ok := y.([]any); ok {
			for i := range max(len(a), len(b)) {
				var left, right any = absent{}, absent{}
				if i < len(a) {
					left = a[i]
				}
				if i < len(b) {
					right = b[i]
				}
				if !reflect.DeepEqual(left, right) {
					return firstDifference(fmt.Sprintf("%s/%d", path, i), left, right)
				}
			}
		}
	}
	if path == "" {
		path = "$"
	}
	return path, x, y
}
