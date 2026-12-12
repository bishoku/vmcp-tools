package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/spf13/cobra"
)

type stage struct {
	Name         string `json:"name"`
	State        string `json:"state"`
	Milliseconds int64  `json:"durationMs"`
}
type verification struct {
	SchemaVersion   int         `json:"schemaVersion"`
	Compiler        string      `json:"compiler"`
	CompilerVersion string      `json:"compilerVersion,omitempty"`
	Version         string      `json:"pluginVersion,omitempty"`
	Tools           []string    `json:"tools"`
	Tests           int         `json:"tests"`
	Skipped         int         `json:"skippedTests"`
	Scenarios       int         `json:"passedScenarios"`
	Digest          string      `json:"sha256,omitempty"`
	Stages          []stage     `json:"stages"`
	Warnings        []string    `json:"warnings"`
	Failure         *diagnostic `json:"failure,omitempty"`
}

func verifyCommand() *cobra.Command {
	c := &cobra.Command{Use: "verify", Short: "Test and mock a freshly built managed plugin without updating dist", Args: cobra.NoArgs}
	compiler := c.Flags().String("compiler", "tinygo", "tinygo or go")
	tool := c.Flags().String("tool", "", "limit native tests and scenarios (build always includes all tools)")
	require := c.Flags().Bool("require-tests", false, "require a passing native test in each selected tool package")
	completeTools(c)
	console.Output(c)
	c.RunE = func(c *cobra.Command, _ []string) error {
		r := verification{SchemaVersion: 1, Compiler: *compiler, Warnings: []string{}}
		err := r.run(c, *tool, *require)
		if structured(c) {
			return errors.Join(err, console.Print(c, r))
		}
		w := c.OutOrStdout()
		fmt.Fprintf(w, "%s · plugin %s · tools %s\n", r.CompilerVersion, r.Version, strings.Join(r.Tools, ", "))
		for _, s := range r.Stages {
			fmt.Fprintf(w, "%s: %s (%d ms)\n", s.Name, s.State, s.Milliseconds)
		}
		for _, warning := range r.Warnings {
			fmt.Fprintln(w, "Warning:", warning)
		}
		fmt.Fprintf(w, "%d native tests, %d skipped, %d scenarios passed\n", r.Tests, r.Skipped, r.Scenarios)
		if r.Digest != "" {
			fmt.Fprintln(w, "SHA-256", r.Digest)
		}
		return err
	}
	return c
}
func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func (r *verification) run(c *cobra.Command, tool string, require bool) error {
	var p project
	var manifest contract.Manifest
	var file string
	var err error
	var dir string
	defer func() {
		if dir != "" {
			os.RemoveAll(dir)
		}
	}()
	steps := []struct {
		name string
		run  func() error
	}{
		{"preflight", func() error {
			if _, err = toolchain(r.Compiler); err != nil {
				return err
			}
			cmd := exec.Command(r.Compiler, "version")
			cmd.Env = pluginEnvironment()
			version, e := cmd.Output()
			if e != nil {
				return e
			}
			r.CompilerVersion = strings.TrimSpace(string(version))
			p, err = loadProject()
			if err != nil {
				return err
			}
			r.Version = p.Version
			r.Tools = slices.Sorted(maps.Keys(p.Tools))
			if tool != "" {
				if _, ok := p.Tools[tool]; !ok {
					return fmt.Errorf("unknown tool %s", tool)
				}
				r.Tools = []string{tool}
			}
			return nil
		}},
		{"generate", func() error {
			manifest, err = verificationManifest(p)
			return err
		}},
		{"test", func() error { return r.native(c, p, tool, require) }},
		{"build", func() error {
			dir, err = os.MkdirTemp("", "vmcp-verify-")
			if err != nil {
				return err
			}
			file = filepath.Join(dir, "plugin.vmcp")
			if err = buildManifest(r.Compiler, true, file, manifest, c.ErrOrStderr()); err != nil {
				return err
			}
			data, e := os.ReadFile(file)
			if e != nil {
				return e
			}
			r.Digest = digest(data)
			return nil
		}},
		{"mock", func() error {
			cases, e := scenarios("", tool, "")
			if e != nil {
				return e
			}
			seen := map[string]bool{}
			for _, s := range cases {
				seen[s.Tool] = true
			}
			for _, n := range r.Tools {
				if !seen[n] {
					return fmt.Errorf("no mock scenarios for %s", n)
				}
			}
			pkg, e := readArtifact(file)
			if e != nil {
				return e
			}
			return runCases(pkg, cases, func(s scenario) { r.Scenarios++ })
		}},
	}
	for _, step := range steps {
		r.Stages = append(r.Stages, stage{Name: step.name, State: "skipped"})
	}
	for i, step := range steps {
		start := time.Now()
		e := step.run()
		s := &r.Stages[i]
		s.Milliseconds = time.Since(start).Milliseconds()
		if e != nil {
			s.State = "failed"
			r.Failure = &diagnostic{Code: "VERIFY_" + strings.ToUpper(step.name) + "_FAILED", Message: e.Error()}
			if errors.Is(e, errStale) {
				r.Failure.HelpArgs = []string{"composite-rest", "generate"}
			}
			if step.name == "mock" {
				r.Failure.HelpArgs = []string{"composite-rest", "mock", "--lint"}
			}
			return fmt.Errorf("%s: %w", step.name, e)
		}
		s.State = "passed"
	}
	return nil
}

// Count completed tests by package so a passing shared package cannot hide an empty tool.
func (r *verification) native(c *cobra.Command, p project, tool string, require bool) error {
	mod, err := moduleInfo()
	if err != nil {
		return err
	}
	pattern := "./..."
	if tool != "" {
		pattern = "./" + p.dir(tool)
	}
	cmd := exec.CommandContext(c.Context(), "go", "test", "-count=1", "-json", pattern)
	cmd.Env = pluginEnvironment()
	cmd.Stderr = c.ErrOrStderr()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	dec := json.NewDecoder(out)
	passed := map[string]bool{}
	for {
		var event struct{ Action, Package, Test, Output string }
		if err = dec.Decode(&event); err != nil {
			break
		}
		if event.Action == "output" || event.Action == "build-output" {
			fmt.Fprint(c.ErrOrStderr(), event.Output)
		}
		if event.Test == "" || strings.Contains(event.Test, "/") {
			continue
		}
		switch event.Action {
		case "pass":
			r.Tests++
			passed[event.Package] = true
		case "skip":
			r.Skipped++
		case "fail":
			r.Tests++
		}
	}
	if err != io.EOF {
		out.Close()
		cmd.Wait()
		return err
	}
	if err = cmd.Wait(); err != nil {
		return err
	}
	for _, n := range r.Tools {
		if !passed[mod.Module.Mod.Path+"/"+filepath.ToSlash(p.dir(n))] {
			r.Warnings = append(r.Warnings, "no passing native tests for "+n)
		}
	}
	if require && len(r.Warnings) > 0 {
		return errors.New(strings.Join(r.Warnings, ", "))
	}
	return nil
}

func verificationManifest(p project) (contract.Manifest, error) {
	m, files, err := plan(p, true)
	if err != nil {
		return m, err
	}
	if err = currentFiles(files); err != nil {
		return m, err
	}
	return checkedManifest(m)
}
