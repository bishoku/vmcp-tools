package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/spf13/cobra"
)

func exclusion(op management.Operation) string {
	switch {
	case !op.Enabled:
		return "Operation disabled"
	case op.Method != "GET":
		return op.Method + " unsupported (requires GET)"
	case !op.ReadOnly:
		return "Read-only disabled on REST operation"
	default:
		return ""
	}
}

type discovery struct {
	owner   scope
	targets []management.Target
	visible []management.Upstream
}

func (s scope) scoped() bool { return s.team != "" || s.tenant }

func (s scope) discover(ctx context.Context, client *management.Client) (discovery, error) {
	d := discovery{owner: s}
	if s.team != "" && s.tenant {
		return d, errors.New("choose one owner scope")
	}
	if s.scoped() {
		targets, err := client.Targets(ctx, s.team)
		d.targets = targets
		return d, err
	}
	all, err := client.List(ctx)
	if err != nil {
		return d, err
	}
	d.visible = all
	for _, u := range all {
		if u.Kind != "rest" || !u.Enabled || u.Rest == nil {
			continue
		}
		t := management.Target{Upstream: u.Slug}
		for _, op := range u.Rest.Operations {
			if exclusion(op) == "" {
				t.Operations = append(t.Operations, op.Name)
			}
		}
		if len(t.Operations) > 0 {
			d.targets = append(d.targets, t)
		}
	}
	return d, nil
}

type explanation struct {
	Upstream  string `json:"upstream"`
	Operation string `json:"operation"`
	Eligible  bool   `json:"eligible"`
	Reason    string `json:"reason"`
}

func matchesTarget(slug, name, query string) bool {
	return strings.Contains(strings.ToLower(slug+" "+name), strings.ToLower(query))
}

// Scoped eligibility comes from the gateway. Its response contains allowed names
// only, so a policy or permission exclusion cannot be attributed more precisely.
func (d discovery) explain(ctx context.Context, client *management.Client, query string) ([]explanation, error) {
	if d.owner.scoped() {
		all, err := client.List(ctx)
		if err != nil {
			return nil, err
		}
		d.visible = all
	}
	type key struct{ slug, name string }
	allowed := map[key]bool{}
	for _, t := range d.targets {
		for _, n := range t.Operations {
			allowed[key{t.Upstream, n}] = true
		}
	}
	rows := []explanation{}
	add := func(slug, name, reason string) {
		k := key{slug, name}
		ok := allowed[k]
		delete(allowed, k)
		if !matchesTarget(slug, name, query) {
			return
		}
		switch {
		case ok && d.owner.scoped():
			reason = "Allowed by gateway for selected owner"
		case ok:
			reason = "Read-only GET candidate (owner policy unchecked)"
		case reason == "":
			reason = "Excluded by gateway for this owner (check catalog access and invocation policy)"
		}
		rows = append(rows, explanation{slug, name, ok, reason})
	}
	for _, u := range d.visible {
		if u.Kind != "rest" {
			continue
		}
		reason := ""
		switch {
		case !u.Enabled:
			reason = "Upstream disabled"
		case d.owner.team != "" && u.Team != d.owner.team:
			reason = "Outside selected team"
		case u.Rest == nil:
			reason = "REST definition unavailable"
		case len(u.Rest.Operations) == 0:
			reason = "No REST operations configured"
		}
		if u.Rest == nil || len(u.Rest.Operations) == 0 {
			add(u.Slug, "", reason)
			continue
		}
		for _, op := range u.Rest.Operations {
			why := reason
			if why == "" {
				why = exclusion(op)
			}
			add(u.Slug, op.Name, why)
		}
	}
	for k := range allowed {
		add(k.slug, k.name, "")
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Upstream == rows[j].Upstream {
			return rows[i].Operation < rows[j].Operation
		}
		return rows[i].Upstream < rows[j].Upstream
	})
	return rows, nil
}

func (d discovery) print(c *cobra.Command, client *management.Client, query string) error {
	items, err := d.explain(c.Context(), client, query)
	if err != nil {
		return err
	}
	filters, _ := c.Flags().GetStringSlice("upstream")
	if len(filters) > 0 {
		items = slices.DeleteFunc(items, func(x explanation) bool { return !slices.Contains(filters, x.Upstream) })
	}
	rows := [][]string{{"UPSTREAM", "OPERATION", "ELIGIBLE", "REASON"}}
	for _, item := range items {
		status := "No"
		if item.Eligible {
			status = "Yes"
		}
		rows = append(rows, []string{item.Upstream, item.Operation, status, item.Reason})
	}
	if console.Compact(c) && len(items) == 0 {
		_, err = fmt.Fprintln(c.OutOrStdout(), "No matching visible REST operations. Check the search term, context and upstream read permissions.")
		return err
	}
	return console.Print(c, items, rows...)
}

func (d discovery) unavailable(c *cobra.Command, client *management.Client, slug, name string) error {
	items, err := d.explain(c.Context(), client, "")
	if err != nil {
		return err
	}
	counts := map[string]int{}
	for _, item := range items {
		if slug != "" && item.Upstream != slug || name != "" && item.Operation != name || item.Eligible {
			continue
		}
		counts[item.Reason]++
	}
	hint := "vmcp-tools composite-rest dependency search --explain"
	if d.owner.team != "" {
		hint += " --team " + fmt.Sprintf("%q", d.owner.team)
	} else if d.owner.tenant {
		hint += " --tenant"
	}
	if len(counts) == 0 {
		return fmt.Errorf("no matching visible REST operations. Check the context, names and upstream read permissions. Run %s", hint)
	}
	var reasons []string
	for reason, n := range counts {
		reasons = append(reasons, fmt.Sprintf("%s (%d)", reason, n))
	}
	sort.Strings(reasons)
	return fmt.Errorf("no eligible REST operations. %s. Run %s", strings.Join(reasons, ", "), hint)
}
