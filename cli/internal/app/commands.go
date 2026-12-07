package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/internal/console"
	"github.com/spf13/cobra"
)

func Run(args []string) error {
	return execute(args, func() error {
		// Preserve hand-authored c1 packages without rewriting their schemas.
		if _, err := os.Stat(config); os.IsNotExist(err) {
			if _, err := os.Stat("plugin.json"); err == nil {
				return nil
			}
		}
		return syncManaged()
	})
}

func execute(args []string, prepare func() error) error {
	version := moduleVersion()
	if version == "" {
		version = "(development)"
	}
	root := &cobra.Command{Use: "vmcp-tools", Short: "Develop and manage vMCP resources", Version: version + " (default SDK " + defaultSDK + ", plugin ABI c1)", SilenceUsage: true, SilenceErrors: true}
	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")
	options := &console.Options{}
	options.Install(root)
	composite := newCompositeCommand(prepare)
	composite.AddCommand(dependencyCommands(options), publishCommand(options, prepare))
	serializeProjectWrites(composite)
	root.AddCommand(composite, &cobra.Command{Use: "version", Short: "Print CLI and plugin ABI versions", Args: cobra.NoArgs, Run: func(c *cobra.Command, _ []string) { fmt.Fprintln(c.OutOrStdout(), root.Name(), root.Version) }})
	root.SetArgs(args)
	return root.Execute()
}

func newCompositeCommand(prepare func() error) *cobra.Command {
	group := &cobra.Command{Use: "composite-rest", Short: "Develop a Composite REST plugin"}
	group.AddCommand(
		&cobra.Command{Use: "initialize [module [directory]]", Short: "Create an empty Go plugin project", Args: cobra.MaximumNArgs(2), RunE: func(_ *cobra.Command, a []string) error { return initialize(a) }},
		&cobra.Command{Use: "generate", Short: "Refresh plugin.json and WASI exports from Go source", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error { return syncManaged() }},
		&cobra.Command{Use: "test", Short: "Refresh generated files and run native Go tests", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error {
			if e := prepare(); e != nil {
				return e
			}
			return command(exec.Command("go", "test", "./..."))
		}},
		&cobra.Command{Use: "validate FILE", Short: "Verify a compiled plugin package", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, a []string) error {
			p, e := readArtifact(a[0])
			if e != nil {
				return e
			}
			return validate(p)
		}},
		agentCommands(), newToolCommand(), newCheckCommand(prepare), newBuildCommand(prepare), newMockCommand(prepare))
	return group
}

func newToolCommand() *cobra.Command {
	group := &cobra.Command{Use: "tool", Short: "Manage tools in this plugin"}
	group.AddCommand(
		namedTool("add", "Create a typed handler stub", addTool),
		namedTool("remove", "Archive the handler and remove its export", removeTool),
		namedTool("describe", "Print schemas, dependencies and local bindings as JSON", describeTool),
		&cobra.Command{Use: "list", Short: "List tool names", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			m, _, err := generate()
			if err != nil {
				return err
			}
			for _, tool := range m.Tools {
				fmt.Fprintln(c.OutOrStdout(), tool.Name)
			}
			return nil
		}})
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
	var raw bool
	c := sourceCommand("build", "Compile and validate plugin.vmcp", prepare, func(compiler string) error {
		if raw && compiler != "go" {
			return errors.New("--raw applies only to the Go linker")
		}
		return build(compiler, !raw, "plugin.vmcp")
	})
	c.Flags().BoolVar(&raw, "raw", false, "Preserve standard Go linker output")
	return c
}

func newMockCommand(prepare func() error) *cobra.Command {
	var fixture, artifact string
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
		return mockFile(file, fixture)
	})
	c.Flags().StringVar(&fixture, "fixtures", "mock.json", "Scenario file")
	c.Flags().StringVar(&artifact, "package", "", "Use a compiled package without building")
	source := c.RunE
	c.RunE = func(c *cobra.Command, a []string) error {
		if c.Flags().Changed("package") {
			if c.Flags().Changed("compiler") {
				return errors.New("cannot select compiler for an existing package")
			}
			return mockFile(artifact, fixture)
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
		files, _ := filepath.Glob("tool_*_handler.go")
		for _, file := range files {
			name := strings.TrimSuffix(strings.TrimPrefix(file, "tool_"), "_handler.go")
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
