package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/bishoku/vmcp-tools/internal/toolschema"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
)

//go:embed template/*.go template/plugin.json template/mock.json
var template embed.FS

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// A versioned Go install embeds the resolved module version, including pseudo-versions.
// Local builds can have a dirty VCS suffix that cannot be fetched as a module.
func moduleVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(bi.Main.Version, "v") && !strings.HasSuffix(bi.Main.Version, "+dirty") {
		return bi.Main.Version
	}
	return ""
}

func run(args []string) error {
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		version := moduleVersion()
		if version == "" {
			version = "(development)"
		}
		fmt.Printf("vmcp-tools %s (plugin ABI c1)\n", version)
		return nil
	}
	if len(args) == 2 && args[0] == "init" {
		return initProject(args[1])
	}
	if len(args) == 1 && args[0] == "test" {
		return command(exec.Command("go", "test", "./..."))
	}
	if len(args) > 0 && (args[0] == "check" || args[0] == "build" || args[0] == "mock") {
		flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
		compiler := flags.String("compiler", "tinygo", "tinygo or go")
		var fixture, artifact string
		if args[0] == "mock" {
			flags.StringVar(&fixture, "fixtures", "mock.json", "scenario file")
			flags.StringVar(&artifact, "package", "", "existing package instead of building source")
		}
		var raw bool
		if args[0] == "build" {
			flags.BoolVar(&raw, "raw", false, "preserve Go linker output")
		}
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return errors.New("unexpected argument")
		}
		if *compiler != "go" && *compiler != "tinygo" {
			return errors.New("compiler must be go or tinygo")
		}
		if args[0] == "mock" && artifact != "" {
			selected := false
			flags.Visit(func(f *flag.Flag) {
				if f.Name == "compiler" {
					selected = true
				}
			})
			if selected {
				return errors.New("cannot select compiler for an existing package")
			}
			return mockFile(artifact, fixture)
		}
		if *compiler == "tinygo" {
			if _, err := exec.LookPath("tinygo"); err != nil {
				return errors.New("install TinyGo and wasm-opt on PATH or explicitly select --compiler go")
			}
		}
		if args[0] == "check" {
			if _, err := readManifest(); err != nil {
				return err
			}
			return checkSource(*compiler)
		}
		if raw && *compiler != "go" {
			return errors.New("--raw applies only to the Go linker")
		}
		if args[0] == "mock" {
			dir, err := os.MkdirTemp("", "vmcp-mock-*")
			if err != nil {
				return err
			}
			defer os.RemoveAll(dir)
			file := filepath.Join(dir, "plugin.vmcp")
			if err := build(*compiler, true, file); err != nil {
				return err
			}
			return mockFile(file, fixture)
		}
		return build(*compiler, !raw, "plugin.vmcp")
	}
	if len(args) == 2 && args[0] == "validate" {
		p, err := readArtifact(args[1])
		if err != nil {
			return err
		}
		return validate(p)
	}
	return errors.New("usage: vmcp-tools version | init DIR | test | mock [--fixtures FILE] [--package FILE | --compiler tinygo|go] | check [--compiler go|tinygo] | build [--compiler go|tinygo] [--raw] | validate FILE")
}
func command(cmd *exec.Cmd) error {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func initProject(dir string) error {
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	entries, err := template.ReadDir("template")
	if err != nil {
		return err
	}
	for _, e := range entries {
		b, err := template.ReadFile("template/" + e.Name())
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(dir, e.Name()), b, 0644); err != nil {
			return err
		}
	}
	version := moduleVersion()
	if version == "" {
		version = "v0.0.0"
	}
	mod := "module example.com/plugin\n\ngo 1.27.2\n\nrequire github.com/bishoku/vmcp-tools " + version + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0644); err != nil {
		return err
	}
	fmt.Printf("Created %s with SDK %s.\n", dir, version)
	if version == "v0.0.0" {
		fmt.Println("For this development build, first run go mod edit -replace github.com/bishoku/vmcp-tools=/absolute/path/to/vmcp-tools inside the project.")
	}
	fmt.Println("In the project directory, run go mod tidy, vmcp-tools test and vmcp-tools mock.")
	return nil
}
func build(compiler string, pack bool, output string) error {
	var p contract.Package
	if err := checkSource(compiler); err != nil {
		return err
	}
	p.SourceCheck = contract.StatelessProfile
	manifest, err := readManifest()
	if err != nil {
		return err
	}
	p.Manifest = manifest
	dir, err := os.MkdirTemp("", "vmcp-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "guest.wasm")
	args := []string{"-o", wasm, "."}
	if compiler == "tinygo" {
		args = append([]string{"-no-debug"}, args...)
	} else {
		args = append([]string{"-trimpath", "-buildvcs=false"}, args...)
	}
	if err = command(guestCommand(compiler, "build", args...)); err != nil {
		return err
	}
	p.WASM, err = os.ReadFile(wasm)
	if err != nil {
		return err
	}
	raw := p.WASM
	if pack && compiler == "go" {
		p.WASM = coalesceGoData(raw)
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if len(b) > contract.MaxPackage && pack && compiler == "go" {
		p.WASM = raw
		b, err = json.Marshal(p)
		if err != nil {
			return err
		}
	}
	if len(b) > contract.MaxPackage {
		return errors.New("package too large")
	}
	if err = validate(p); err != nil {
		return err
	}
	return os.WriteFile(output, b, 0644)
}
func validate(p contract.Package) error {
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigInterpreter().WithMemoryLimitPages(4096))
	defer r.Close(ctx)
	_, err := compileChecked(ctx, r, p)
	return err
}

// Validation only instantiates the trusted WASI host. Guest code runs in mock.
func compileChecked(ctx context.Context, r wazero.Runtime, p contract.Package) (wazero.CompiledModule, error) {
	if err := contract.CheckProfile(p); err != nil {
		return nil, err
	}
	code, err := contract.Compile(ctx, r, p)
	if err != nil {
		return nil, err
	}
	if err := contract.CheckReset(code); err != nil {
		return nil, err
	}
	_, err = wasi_snapshot_preview1.Instantiate(ctx, r)
	if err != nil {
		return nil, err
	}
	if err := contract.CheckWASI(code, r.Module(wasi_snapshot_preview1.ModuleName)); err != nil {
		return nil, err
	}
	return code, nil
}

func readManifest() (contract.Manifest, error) {
	var m contract.Manifest
	b, err := os.ReadFile("plugin.json")
	if err != nil {
		return m, err
	}
	if !toolschema.UnambiguousJSON(b) {
		return m, errors.New("invalid or ambiguous plugin.json")
	}
	if err := contract.Decode(b, &m); err != nil {
		return m, err
	}
	if err := contract.ValidateManifest(contract.Package{Manifest: m}); err != nil {
		return m, err
	}
	if m.ABI != "c1" {
		return m, errors.New("use abi c1, declare tools and bump the package version")
	}
	return m, validateTools(m)
}

func validateTools(m contract.Manifest) error {
	for _, t := range m.Tools {
		if err := toolschema.PluginTool(t).Validate(); err != nil {
			return fmt.Errorf("tool %s: %w", t.Name, err)
		}
	}
	return nil
}

func readArtifact(path string) (contract.Package, error) {
	var p contract.Package
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, contract.MaxPackage+1))
	if err != nil {
		return p, err
	}
	if len(b) > contract.MaxPackage || !toolschema.UnambiguousJSON(b) {
		return p, errors.New("oversized, invalid or ambiguous package")
	}
	if err := contract.Decode(b, &p); err != nil {
		return p, err
	}
	if err := contract.CheckProfile(p); err != nil {
		return p, err
	}
	if err := contract.ValidateManifest(p); err != nil {
		return p, err
	}
	return p, validateTools(p.Manifest)
}
