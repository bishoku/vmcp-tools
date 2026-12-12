package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/bishoku/vmcp-tools/internal/toolschema"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// A versioned Go install embeds the resolved module version, including pseudo-versions.
// Local builds can have a dirty VCS suffix that cannot be fetched as a module.
func moduleVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(bi.Main.Version, "v") && !strings.HasSuffix(bi.Main.Version, "+dirty") {
		return bi.Main.Version
	}
	return ""
}

func pluginEnvironment() []string {
	env := []string{}
	for _, pair := range os.Environ() {
		if !strings.HasPrefix(pair, "VMCP_MANAGEMENT_TOKEN=") {
			env = append(env, pair)
		}
	}
	return env
}

func command(cmd *exec.Cmd) error {
	if cmd.Env == nil {
		cmd.Env = pluginEnvironment()
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func build(compiler string, pack bool, output string) error {
	manifest, err := readManifest()
	if err != nil {
		return err
	}
	return buildManifest(compiler, pack, output, manifest, os.Stdout)
}
func buildManifest(compiler string, pack bool, output string, manifest contract.Manifest, stdout io.Writer) error {
	var p contract.Package
	if err := checkSource(compiler); err != nil {
		return err
	}
	p.SourceCheck = contract.StatelessProfile
	p.Manifest = manifest
	dir, err := os.MkdirTemp("", "vmcp-build-")
	if err != nil {
		return err
	}

	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "guest.wasm")
	args := []string{"-o", wasm, target()}
	if compiler == "tinygo" {
		args = append([]string{"-no-debug"}, args...)
	} else {
		args = append([]string{"-trimpath", "-buildvcs=false"}, args...)
	}
	cmd := guestCommand(compiler, "build", args...)
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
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
	return replaceGenerated(output, b)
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
	b, err := os.ReadFile(artifact("plugin.json"))
	if err != nil {
		return m, err
	}
	if !toolschema.UnambiguousJSON(b) {
		return m, errors.New("invalid or ambiguous plugin.json")
	}
	if err := contract.Decode(b, &m); err != nil {
		return m, err
	}
	return checkedManifest(m)
}
func checkedManifest(m contract.Manifest) (contract.Manifest, error) {
	if m.ABI == "c1" && len(m.Tools) == 0 {
		return m, errors.New("empty plugin: run vmcp-tools composite-rest tool add")
	}
	for _, tool := range m.Tools {
		if len(tool.Dependencies) == 0 {
			return m, fmt.Errorf("tool %s needs a dependency: declare it in vmcp.yaml", tool.Name)
		}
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
