package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/spf13/cobra"
)

type prompts struct {
	in  *bufio.Scanner
	out io.Writer
}

func promptFor(c *cobra.Command) prompts {
	return prompts{bufio.NewScanner(c.InOrStdin()), c.ErrOrStderr()}
}

func (p prompts) ask(label, def string) (string, error) {
	fmt.Fprint(p.out, label)
	if def != "" {
		fmt.Fprintf(p.out, " [%s]", def)
	}
	fmt.Fprint(p.out, " > ")
	if !p.in.Scan() {
		if err := p.in.Err(); err != nil {
			return "", err
		}
		return "", errors.New("input closed, cancelled")
	}
	s := strings.TrimSpace(p.in.Text())
	if s == "" {
		s = def
	}
	return s, nil
}

func yes(s string) bool { return strings.EqualFold(s, "y") || strings.EqualFold(s, "yes") }

func selection(s string, n int) []int {
	if s == "all" {
		s = fmt.Sprintf("1-%d", n)
	}
	seen := map[int]bool{}
	for _, part := range strings.Fields(strings.ReplaceAll(s, ",", " ")) {
		a, b, span := strings.Cut(part, "-")
		if !span {
			b = a
		}
		lo, e := strconv.Atoi(a)
		hi, f := strconv.Atoi(b)
		if e != nil || f != nil || lo < 1 || hi > n || hi < lo {
			return nil
		}
		for i := lo; i <= hi; i++ {
			seen[i-1] = true
		}
	}
	var out []int
	for i := 0; i < n; i++ {
		if seen[i] {
			out = append(out, i)
		}
	}
	return out
}

func (p prompts) choose(label string, items []string) ([]int, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("no available choices for %s", label)
	}
	visible := selection("all", len(items))
	for {
		fmt.Fprintln(p.out, "\n"+label)
		for i, index := range visible {
			fmt.Fprintf(p.out, "  %d  %s\n", i+1, items[index])
		}
		def := ""
		if len(visible) == 1 {
			def = "1"
		}
		s, err := p.ask("Select numbers (1,3-5 or all), /filter, / to reset, q to cancel", def)
		if err != nil {
			return nil, err
		}
		if s == "q" {
			return nil, errors.New("selection cancelled")
		}
		if strings.HasPrefix(s, "/") {
			query := strings.ToLower(strings.TrimPrefix(s, "/"))
			visible = nil
			for i, item := range items {
				if strings.Contains(strings.ToLower(item), query) {
					visible = append(visible, i)
				}
			}
			if len(visible) == 0 {
				fmt.Fprintln(p.out, "No matches. Enter / to show all choices.")
			}
			continue
		}
		ids := selection(s, len(visible))
		if len(ids) > 0 {
			for i, index := range ids {
				ids[i] = visible[index]
			}
			return ids, nil
		}
		fmt.Fprintln(p.out, "Choose one or more numbers from the list.")
	}
}

type pick struct{ name, upstream, operation string }

func available(name string, target pick, existing map[string]binding, chosen []pick) bool {
	if !valid.MatchString(name) {
		return false
	}
	id := dependency.Identifier(name)
	for n, b := range existing {
		if dependency.Identifier(n) == id && (n != name || b.Upstream != target.upstream || b.Operation != target.operation) {
			return false
		}
	}
	for _, x := range chosen {
		if x.name != "" && dependency.Identifier(x.name) == id {
			return false
		}
	}
	return true
}

func suggest(x pick, p project, chosen []pick) string {
	for _, n := range bindingNames(p) {
		b := p.Bindings[n]
		if b.Upstream == x.upstream && b.Operation == x.operation && available(n, x, p.Bindings, chosen) {
			return n
		}
	}
	if available(x.operation, x, p.Bindings, chosen) {
		return x.operation
	}
	base := x.upstream + "_" + x.operation
	if len(base) > 116 || !valid.MatchString(base) {
		base = "dependency"
	}
	name := base
	for i := 2; !available(name, x, p.Bindings, chosen); i++ {
		name = fmt.Sprintf("%s_%d", base, i)
	}
	return name
}

func selectDependencies(c *cobra.Command, d *catalog, p project, tools []string, upstream, operation string) ([]pick, []string, error) {
	ui := promptFor(c)
	found, err := d.scope.discover(c.Context(), d.client)
	if err != nil {
		return nil, nil, err
	}
	targets := found.targets
	if len(targets) == 0 {
		return nil, nil, found.unavailable(c, d.client, upstream, operation)
	}
	d.targets = targets
	var providers []string
	for _, t := range targets {
		providers = append(providers, t.Upstream)
	}
	ids := []int{slices.Index(providers, upstream)}
	if upstream == "" {
		ids, err = ui.choose("REST upstreams", providers)
		if err != nil {
			return nil, nil, err
		}
	} else if ids[0] < 0 {
		return nil, nil, found.unavailable(c, d.client, upstream, operation)
	}
	var picks []pick
	for _, i := range ids {
		t := targets[i]
		ops := []int{slices.Index(t.Operations, operation)}
		if operation == "" {
			ops, err = ui.choose("Operations in "+t.Upstream, t.Operations)
			if err != nil {
				return nil, nil, err
			}
		} else if ops[0] < 0 {
			return nil, nil, found.unavailable(c, d.client, t.Upstream, operation)
		}
		for _, j := range ops {
			x := pick{upstream: t.Upstream, operation: t.Operations[j]}
			x.name = suggest(x, p, picks)
			picks = append(picks, x)
		}
	}
	if len(tools) == 0 {
		names := slices.Sorted(maps.Keys(p.Tools))
		if len(names) == 1 {
			tools = names
		} else {
			ids, err := ui.choose("Local tools for these dependencies", names)
			if err != nil {
				return nil, nil, err
			}
			for _, i := range ids {
				tools = append(tools, names[i])
			}
		}
	}
	for {
		fmt.Fprintf(ui.out, "\nAdd to %s\n", strings.Join(tools, ", "))
		for i, x := range picks {
			fmt.Fprintf(ui.out, "  %d  %-24s  <-  %s / %s\n", i+1, x.name, x.upstream, x.operation)
		}
		answer, err := ui.ask("Save (y), rename by row number, or cancel (n)", "n")
		if err != nil {
			return nil, nil, err
		}
		if yes(answer) {
			return picks, tools, nil
		}
		if strings.EqualFold(answer, "n") {
			return nil, nil, errors.New("selection cancelled")
		}
		i, err := strconv.Atoi(answer)
		if err != nil || i < 1 || i > len(picks) {
			continue
		}
		x := &picks[i-1]
		name, err := ui.ask("Logical dependency name", x.name)
		if err != nil {
			return nil, nil, err
		}
		if name == x.name {
			continue
		}
		if !available(name, *x, p.Bindings, picks) {
			fmt.Fprintln(ui.out, "Choose a valid, unique name.")
			continue
		}
		x.name = name
	}
}

func addDependencies(c *cobra.Command, d *catalog, p project, picks []pick, tools []string) error {
	if len(tools) == 0 {
		return errors.New("provide --tool")
	}
	for _, tool := range tools {
		if !valid.MatchString(tool) {
			return errors.New("invalid tool")
		}
		if _, ok := p.Tools[tool]; !ok {
			return fmt.Errorf("unknown tool %q", tool)
		}
	}
	for _, x := range picks {
		if !valid.MatchString(x.name) || x.upstream == "" || x.operation == "" {
			return errors.New("provide a valid name, --upstream and --operation")
		}
		b, exists := p.Bindings[x.name]
		if exists && (b.Upstream != x.upstream || b.Operation != x.operation) {
			return errors.New("remove the existing binding before changing its target")
		}
		b.Upstream = x.upstream
		b.Operation = x.operation
		b.Tools = append(b.Tools, tools...)
		slices.Sort(b.Tools)
		b.Tools = slices.Compact(b.Tools)
		remote, err := d.resolve(c.Context(), b)
		if err != nil {
			return fmt.Errorf("%s/%s: %w", x.upstream, x.operation, err)
		}
		if b.Contract != nil && remote.Hash != b.Contract.Hash {
			return fmt.Errorf("%s changed, review dependency diff and sync first", x.name)
		}
		b.Contract = remote
		p.Bindings[x.name] = b
		for _, name := range tools {
			t := p.Tools[name]
			if !slices.Contains(t.Dependencies, x.name) {
				t.Dependencies = append(t.Dependencies, x.name)
				slices.Sort(t.Dependencies)
				p.Tools[name] = t
			}
		}
	}
	if err := saveProject(p); err != nil {
		return err
	}
	fmt.Fprintf(c.ErrOrStderr(), "Saved %d dependencies for %s in vmcp.yaml. See internal/gen/dependencies for Go helpers.\n", len(picks), strings.Join(tools, ", "))
	return nil
}
