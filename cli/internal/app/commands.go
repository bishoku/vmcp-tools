package app

import (
	"errors"
	"fmt"
	"go.yaml.in/yaml/v3"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/spf13/cobra"
)

func Run(args []string) error {
	return execute(args, prepareProject)
}

func prepareProject() error {
	// Preserve hand-authored c1 packages without rewriting their schemas.
	if _, err := os.Stat(config); os.IsNotExist(err) {
		if _, err := os.Stat("plugin.json"); err == nil {
			return nil
		}
	}
	return syncManaged()
}

func execute(args []string, prepare func() error) error {
	root := newRootCommand(prepare)
	root.SetArgs(args)
	return root.Execute()
}

// NewRootCommand builds the same command tree used by Run for documentation.
func NewRootCommand() *cobra.Command { return newRootCommand(prepareProject) }

func newRootCommand(prepare func() error) *cobra.Command {
	version := moduleVersion()
	if version == "" {
		version = "(development)"
	}
	root := &cobra.Command{Use: "vmcp-tools", Short: "Develop and manage vMCP resources", Version: version + " (default SDK " + defaultSDK + ", plugin ABI c1)", SilenceUsage: true, SilenceErrors: true}
	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")
	options := &console.Options{}
	options.Install(root)
	root.PersistentFlags().Bool("non-interactive", false, "reject missing prompt inputs without reading the terminal")
	composite := newCompositeCommand(prepare)
	composite.AddCommand(dependencyCommands(options), publishCommand(options, prepare))
	serializeProjectWrites(composite)
	withinProject(composite)
	root.AddCommand(composite, &cobra.Command{Use: "version", Short: "Print CLI and plugin ABI versions", Args: cobra.NoArgs, Run: func(c *cobra.Command, _ []string) { fmt.Fprintln(c.OutOrStdout(), root.Name(), root.Version) }})
	requireInputs(root)
	return root
}

func newCompositeCommand(prepare func() error) *cobra.Command {
	group := &cobra.Command{Use: "composite-rest", Short: "Develop a Composite REST plugin"}
	group.AddCommand(
		&cobra.Command{Use: "initialize [module [directory]]", Short: "Create a Go plugin project", Args: cobra.MaximumNArgs(2), RunE: func(c *cobra.Command, a []string) error {
			example, _ := c.Flags().GetString("example")
			return initializeExample(a, example)
		}},
		generationCommand(), inventoryCommand(true), verifyCommand(), doctorCommand(),
		&cobra.Command{Use: "test", Short: "Refresh generated files and run native Go tests", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			if e := prepare(); e != nil {
				return e
			}
			pattern := "./..."
			tool, _ := c.Flags().GetString("tool")
			if tool != "" {
				p, e := loadProject()
				if e != nil {
					return e
				}
				if _, ok := p.Tools[tool]; !ok {
					return fmt.Errorf("unknown tool %s", tool)
				}
				pattern = "./" + p.dir(tool)
			}
			return command(exec.Command("go", "test", pattern))
		}},
		&cobra.Command{Use: "validate [FILE]", Short: "Verify a compiled plugin package", Args: cobra.MaximumNArgs(1), RunE: func(_ *cobra.Command, a []string) error {
			file := artifact("plugin.vmcp")
			if len(a) > 0 {
				file = a[0]
			}
			p, e := readArtifact(file)
			if e != nil {
				return e
			}
			return validate(p)
		}},
		agentCommands(), newToolCommand(), newCheckCommand(prepare), newBuildCommand(prepare), newMockCommand(prepare))
	for _, cmd := range group.Commands() {
		if cmd.Name() == "initialize" {
			cmd.Flags().String("example", "", "include a working example (lookup)")
		}
		if cmd.Name() == "test" {
			cmd.Flags().String("tool", "", "test one tool package")
			completeTools(cmd)
		}
	}
	return group
}

func newToolCommand() *cobra.Command {
	group := &cobra.Command{Use: "tool", Short: "Manage tools in this plugin"}
	group.AddCommand(
		namedTool("add", "Create a typed handler stub", addTool),
		removeCommand(),
		describeCommand(),
		inventoryCommand(false))
	return group
}

func sourceCommand(name, summary string, prepare func() error, action func(string) error) *cobra.Command {
	c := &cobra.Command{Use: name, Short: summary, Args: cobra.NoArgs}
	compiler := c.Flags().String("compiler", "tinygo", "WASI compiler (tinygo or go)")
	c.RunE = func(_ *cobra.Command, _ []string) error {
		if *compiler != "go" && *compiler != "tinygo" {
			return errors.New("compiler must be go or tinygo")
		}
		if e := prepare(); e != nil {
			return e
		}
		if *compiler == "tinygo" {
			if _, e := exec.LookPath("tinygo"); e != nil {
				return errors.New("install TinyGo and wasm-opt on PATH or explicitly select --compiler go")
			}
		}
		return action(*compiler)
	}
	return c
}

func newCheckCommand(prepare func() error) *cobra.Command {
	return sourceCommand("check", "Check the manifest and stateless source rules", prepare, func(compiler string) error {
		if _, e := readManifest(); e != nil {
			return e
		}
		return checkSource(compiler)
	})
}

func newBuildCommand(prepare func() error) *cobra.Command {
	var raw, emit bool
	c := sourceCommand("build", "Compile and validate plugin.vmcp", prepare, func(compiler string) error {
		if raw && compiler != "go" {
			return errors.New("--raw applies only to the Go linker")
		}
		file := artifact("plugin.vmcp")
		if err := build(compiler, !raw, file); err != nil {
			return err
		}
		if emit {
			pkg, err := readArtifact(file)
			if err != nil {
				return err
			}
			return replaceGenerated(artifact("plugin.wasm"), pkg.WASM)
		}
		return nil
	})
	c.Flags().BoolVar(&emit, "emit-wasm", false, "also write plugin.wasm")
	c.Flags().BoolVar(&raw, "raw", false, "Preserve standard Go linker output")
	return c
}

func newMockCommand(prepare func() error) *cobra.Command {
	var fixture, artifact, tool, scenarioName string
	c := sourceCommand("mock", "Run fixture scenarios against source or a package", prepare, func(compiler string) error {
		dir, e := os.MkdirTemp("", "vmcp-mock-*")
		if e != nil {
			return e
		}
		defer os.RemoveAll(dir)
		file := filepath.Join(dir, "plugin.vmcp")
		if e := build(compiler, true, file); e != nil {
			return e
		}
		return mockFile(file, fixture, tool, scenarioName)
	})
	c.Flags().StringVar(&fixture, "fixtures", "", "explicit scenario file")
	c.Flags().StringVar(&tool, "tool", "", "select one tool")
	c.Flags().StringVar(&scenarioName, "scenario", "", "select a scenario by name")
	c.Flags().StringVar(&artifact, "package", "", "Use a compiled package without building")
	console.Output(c)
	c.PersistentFlags().Lookup("output").Usage = "json or yaml for --list or --lint"
	completeTools(c)
	list := c.Flags().Bool("list", false, "list matching scenarios without building")
	lint := c.Flags().Bool("lint", false, "validate fixtures against local schemas without building")
	watch := c.Flags().Bool("watch", false, "rerun project scenarios on fixture and source changes")
	c.MarkFlagsMutuallyExclusive("list", "lint", "package", "watch")
	c.MarkFlagsMutuallyExclusive("watch", "fixtures")
	_ = c.RegisterFlagCompletionFunc("scenario", completeScenarios)
	source := c.RunE
	c.RunE = func(c *cobra.Command, a []string) error {
		if structured(c) && !*list && !*lint {
			return errors.New("--output requires --list or --lint")
		}
		if *watch {
			compiler, _ := c.Flags().GetString("compiler")
			return watchMocks(c, compiler, tool, scenarioName)
		}
		if *list || *lint {
			return inspectCases(c, fixture, tool, scenarioName, *lint)
		}
		if c.Flags().Changed("package") {
			if c.Flags().Changed("compiler") {
				return errors.New("cannot select compiler for an existing package")
			}
			return mockFile(artifact, fixture, tool, scenarioName)
		}
		return source(c, a)
	}
	return c
}

func namedTool(name, summary string, action func(string) error) *cobra.Command {
	return &cobra.Command{ValidArgsFunction: completeTool, Use: name + " [name]", Short: summary, Args: cobra.MaximumNArgs(1), RunE: func(_ *cobra.Command, a []string) error {
		if len(a) == 0 {
			n, e := ask("Tool name")
			if e != nil {
				return e
			}
			a = []string{n}
		}
		if !valid.MatchString(a[0]) {
			return errors.New("invalid tool name")
		}
		return action(a[0])
	}}
}

// Completion must work while a handler is being edited, without regenerating files.
func completeTool(c *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
	var names []string
	if len(args) == 0 && c.Name() != "add" {
		cwd, _ := os.Getwd()
		root, _ := projectRoot(cwd)
		raw, _ := os.ReadFile(filepath.Join(root, config))
		var p project
		if yaml.Unmarshal(raw, &p) != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		for name := range p.Tools {
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func requireInputs(group *cobra.Command) {
	for _, cmd := range group.Commands() {
		if cmd.HasSubCommands() {
			requireInputs(cmd)
			continue
		}
		previous := cmd.PreRunE
		cmd.PreRunE = func(c *cobra.Command, a []string) error {
			if enabled, _ := c.Flags().GetBool("non-interactive"); enabled {
				if err := checkInputs(c, a); err != nil {
					return err
				}
			}
			if previous != nil {
				return previous(c, a)
			}
			return nil
		}
	}
}
func checkInputs(c *cobra.Command, a []string) error {
	var missing []string
	flag := func(key string) {
		if strings.TrimSpace(c.Flags().Lookup(key).Value.String()) == "" {
			missing = append(missing, "--"+key)
		}
	}
	switch c.Name() {
	case "initialize":
		if len(a) == 0 {
			missing = append(missing, "MODULE")
		}
	case "add", "remove":
		if len(a) == 0 {
			missing = append(missing, "NAME")
		}
		if c.Parent().Name() == "dependency" && c.Name() == "add" {
			flag("upstream")
			flag("operation")
			if tools, _ := c.Flags().GetStringSlice("tool"); len(tools) == 0 {
				missing = append(missing, "--tool")
			}
		}
	case "publish":
		if yes, _ := c.Flags().GetBool("yes"); !yes {
			missing = append(missing, "--yes")
		}
		flag("repository")
		if scope, _ := c.Flags().GetString("scope"); scope != "tenant" {
			flag("team")
		}
	case "login":
		if stdin, _ := c.Flags().GetBool("token-stdin"); !stdin {
			missing = append(missing, "--token-stdin")
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("--non-interactive requires %s", strings.Join(missing, ", "))
	}
	return nil
}
