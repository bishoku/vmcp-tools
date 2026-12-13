// Command docgen renders the public vmcp-tools command tree without running commands.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/app"
	"github.com/spf13/cobra"
)

type topic struct {
	name, title, guide, example string
}

var topics = []topic{
	{"index", "CLI reference", "../getting-started.md", "vmcp-tools version"},
	{"configuration", "Configuration and authentication", "../../cli/MANAGEMENT.md#connect", "vmcp-tools config get-contexts"},
	{"upstream", "Upstream catalog", "../../cli/MANAGEMENT.md#inspect-authorized-resources", "vmcp-tools upstream list --type rest"},
	{"project", "Projects and agent instructions", "../guides/your-first-plugin.md", "vmcp-tools composite-rest status -o json"},
	{"tools", "Plugin tools", "../reference/vmcp-yaml.md", "vmcp-tools composite-rest tool list -o json"},
	{"dependencies", "REST dependencies", "../guides/managing-contract-drift.md", "vmcp-tools composite-rest dependency list"},
	{"testing", "Tests and WASM mocks", "../reference/mock-fixtures.md", "vmcp-tools composite-rest mock --lint -o json"},
	{"verification", "Verification and packaging", "../guides/ci-cd.md", "vmcp-tools composite-rest verify --compiler go --require-tests -o json"},
	{"publishing", "Publishing", "../../cli/MANAGEMENT.md#publish-a-plugin-version", "vmcp-tools composite-rest publish --help"},
}

// Group commands by task. New descendants follow their parent automatically.
var groups = map[string]string{
	"config": "configuration", "auth": "configuration", "upstream": "upstream",
	"composite-rest": "project", "composite-rest tool": "tools", "composite-rest dependency": "dependencies",
	"composite-rest test": "testing", "composite-rest mock": "testing",
	"composite-rest check": "verification", "composite-rest build": "verification",
	"composite-rest validate": "verification", "composite-rest verify": "verification",
	"composite-rest publish": "publishing",
}

func pages(root *cobra.Command) map[string][]byte {
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	sections := map[string][]*cobra.Command{}
	var walk func(*cobra.Command, string)
	walk = func(c *cobra.Command, group string) {
		if c.Hidden || c.Deprecated != "" {
			return
		}
		c.InitDefaultHelpFlag()
		c.InitDefaultVersionFlag()
		if name := groups[strings.TrimPrefix(c.CommandPath(), root.Name()+" ")]; name != "" {
			group = name
		}
		sections[group] = append(sections[group], c)
		for _, sub := range c.Commands() {
			walk(sub, group)
		}
	}
	walk(root, "index")
	files := map[string][]byte{}
	for _, t := range topics {
		var b bytes.Buffer
		fmt.Fprintf(&b, "<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->\n\n# %s\n\n", t.title)
		if t.name == "index" {
			fmt.Fprint(&b, "[Documentation](../README.md) · [Automation](../agents/structured-output.md) · [Diagnostics](../reference/diagnostics.md)\n\nUse the full command path followed by `--help` for the installed version. Brackets indicate optional arguments. Global flags apply to subcommands. See [file effects](../concepts.md#which-commands-change-files) before running a command in a working tree.\n\n")
			for _, other := range topics[1:] {
				fmt.Fprintf(&b, "- [%s](%s.md)\n", other.title, other.name)
			}
			fmt.Fprintln(&b)
		} else {
			fmt.Fprintf(&b, "[CLI reference](index.md) · [Usage guide](%s)\n\n", t.guide)
		}
		fmt.Fprintf(&b, "```sh\n%s\n```\n\n", t.example)
		for _, c := range sections[t.name] {
			title := c.CommandPath()
			fmt.Fprintf(&b, "- [%s](#%s)\n", title, strings.ReplaceAll(title, " ", "-"))
		}
		for _, c := range sections[t.name] {
			description := c.Short
			if c.Long != "" {
				description = strings.TrimSpace(c.Long)
			}
			fmt.Fprintf(&b, "\n## %s\n\n%s\n\n", c.CommandPath(), description)
			fmt.Fprintf(&b, "```text\n%s", c.UseLine())
			if c.HasAvailableSubCommands() {
				fmt.Fprint(&b, " [command]")
			}
			fmt.Fprintln(&b, "\n```")
			if len(c.Aliases) > 0 {
				fmt.Fprintf(&b, "\nAliases include %s.\n", strings.Join(c.Aliases, ", "))
			}
			if c.Example != "" {
				fmt.Fprintf(&b, "\n```sh\n%s\n```\n", c.Example)
			}
			flags(&b, "Options", c.LocalFlags().FlagUsages())
			flags(&b, "Inherited options", c.InheritedFlags().FlagUsages())
		}
		files[t.name+".md"] = b.Bytes()
	}
	return files
}

func flags(w io.Writer, label, usage string) {
	if usage != "" {
		fmt.Fprintf(w, "\n### %s\n\n```text\n%s\n```\n", label, strings.TrimRight(usage, "\n"))
	}
}

func syncPages(dir string, check bool, files map[string][]byte) error {
	if !check {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	var problems []error
	for _, t := range topics {
		name := t.name + ".md"
		path := filepath.Join(dir, name)
		old, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if bytes.Equal(old, files[name]) {
			continue
		}
		if check {
			problems = append(problems, fmt.Errorf("%s is missing or stale", path))
			continue
		}
		if err = os.WriteFile(path, files[name], 0644); err != nil {
			return err
		}
	}
	return errors.Join(problems...)
}

func main() {
	check := flag.Bool("check", false, "fail on stale documentation without writing")
	dir := flag.String("out", "../docs/cli", "reference directory relative to the CLI module")
	flag.Parse()
	if err := syncPages(*dir, *check, pages(app.NewRootCommand())); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "From the cli directory run go run ./internal/docgen")
		os.Exit(1)
	}
}
