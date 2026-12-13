# Install the CLI

[Documentation](README.md) · [First run](getting-started.md)

Install Go 1.27.5 or later. To install the released CLI into your Go binary directory, run

```sh
go install github.com/bishoku/vmcp-tools/cli/v2/cmd/vmcp-tools@v2.0.2
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
vmcp-tools version
```

If `GOBIN` is empty, the default is the bin directory under GOPATH. Check `command -v vmcp-tools` if an older binary is still selected. The SDK and CLI versions advance independently.

For signed binaries see the [archive verification procedure](../README.md#prebuilt-cli-archives). To test this repository's current branch, run `go install ./cli/cmd/vmcp-tools` at the repository root with the checked-in Go workspace enabled. This build includes changes that may be newer than the published templates.

## Choose a compiler

| Route | Check | Use |
|---|---|---|
| Standard Go | `vmcp-tools composite-rest doctor --compiler go` | Pass `--compiler go` to check, build, source mock, verify and publish |
| TinyGo (default) | `vmcp-tools composite-rest doctor` | Install Go, TinyGo and Binaryen's wasm-opt on PATH |

Doctor reports tool paths and versions. In a project it also inspects the SDK pin and generated files. The CLI never switches compilers automatically. Use the same compiler and inputs when comparing digests.

For optional shell completion, see [shell-specific instructions](cli/index.md#vmcp-tools-completion).
