package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/tetratelabs/wazero"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
)

//go:embed template/*.go template/plugin.json
var template embed.FS

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 2 && args[0] == "init" {
		return initProject(args[1])
	}
	if len(args) == 1 && args[0] == "test" {
		return command(nil, "test", "./...")
	}
	if len(args) == 1 && args[0] == "check" {
		return checkSource()
	}
	if len(args) > 0 && args[0] == "build" {
		flags := flag.NewFlagSet("build", flag.ContinueOnError)
		raw := flags.Bool("raw", false, "preserve Go linker output")
		pooled := flags.Bool("pooled", false, "require the experimental stateless source profile")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return errors.New("unexpected build argument")
		}
		return build(!*raw, *pooled)
	}
	if len(args) == 2 && args[0] == "validate" {
		p, err := contract.Read(args[1])
		if err != nil {
			return err
		}
		return validate(p)
	}
	return errors.New("usage: vmcp-tools init DIR | test | check | build [--raw] [--pooled] | validate FILE")
}
func command(env []string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), env...)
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
	version := "v0.0.0"
	if bi, ok := debug.ReadBuildInfo(); ok && len(bi.Main.Version) > 0 && bi.Main.Version[0] == 'v' {
		version = bi.Main.Version
	}
	mod := "module example.com/plugin\n\ngo 1.27.0\n\nrequire github.com/bishoku/vmcp-tools " + version + "\n"
	fmt.Println("Run go mod tidy. For local development first use go mod edit -replace github.com/bishoku/vmcp-tools=/absolute/path/to/vmcp-tools")
	return os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0644)
}
func build(pack, pooled bool) error {
	var p contract.Package
	if pooled {
		if err := checkSource(); err != nil {
			return err
		}
		p.SourceCheck = contract.StatelessProfile
	}
	b, err := os.ReadFile("plugin.json")
	if err != nil {
		return err
	}
	if err = contract.Decode(b, &p.Manifest); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "vmcp-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "guest.wasm")
	if err = command(guestEnv, "build", "-trimpath", "-buildvcs=false", "-buildmode=c-shared", "-o", wasm, "."); err != nil {
		return err
	}
	p.WASM, err = os.ReadFile(wasm)
	if err != nil {
		return err
	}
	raw := p.WASM
	if pack {
		p.WASM = coalesceGoData(raw)
	}
	b, err = json.Marshal(p)
	if err != nil {
		return err
	}
	if len(b) > contract.MaxPackage && pack {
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
	return os.WriteFile("plugin.vmcp", b, 0644)
}
func validate(p contract.Package) error {
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigInterpreter().WithMemoryLimitPages(4096))
	defer r.Close(ctx)
	_, err := contract.Compile(ctx, r, p)
	return err
}
