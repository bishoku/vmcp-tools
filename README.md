# vmcp-tools

Experimental Go SDK and local CLI for vMCP Composite REST. The C0 format may change. No vMCP credentials, signing keys or server connection are required.

## Try the example

From this checkout with Go 1.27.2 or later, run the following in a shell. Choose a new directory for the example.

```sh
tools="$PWD"
go build -o "$tools/bin/vmcp-tools" ./cmd/vmcp-tools
export PATH="$tools/bin:$PATH"
vmcp-tools init ../customer-overview
cd ../customer-overview
go mod edit -replace="github.com/bishoku/vmcp-tools=$tools"
go mod tidy
vmcp-tools test
vmcp-tools build
vmcp-tools validate plugin.vmcp
```

The local replacement pins the SDK to your checkout during development. The generated module path is a placeholder. Change it and edit the example metadata in `plugin.json` for your project. Run build and test only on trusted source code.

The example looks up an account, requests orders and payments together, then requests risk only for an overdue balance. Implement the typed handler using `sdk.Context.Call` and `Parallel`. The host maps logical names to targets. Batch results follow request order. The native test supplies a mock batch function. The WASI entry point uses the host import.

Build produces a single JSON file containing the manifest and base64 WASM reactor. Validate checks the experimental envelope, ABI names and module shape locally. It cannot establish origin, grant access or enforce deployment limits. Admin upload is planned in vMCP.

## Compatibility

The canonical contract lives in the vMCP repository under `experiments/composite/contract/package.go`. This repository pins a copy under `internal/contract`. Update both together during C0. The vMCP experiment's `verify.sh` compares them and runs a generated package against the host. The SDK has no host runtime dependency.

Run `go test -race ./...` and `go vet ./...` before submitting changes.

## C0 allocation experiment

By default the CLI coalesces nearby active data segments in freshly linked Go
reactors. This trades some package size for less work on every instantiation.
Only disjoint constant offsets in private zero-initialized Go memory are eligible.
The transform preserves other sections and skips unsupported layouts, including
modules with a data count section. Padding is bounded. Use `build --raw` to keep
the original linker output for comparison. Existing packages need rebuilding
to benefit. Package bytes change, so publish a new version when replacing one.

The SDK serializes access to a fixed exchange buffer and copies only the reply
length before clearing it. This reduces guest allocation pressure. Plugin
globals, retained objects and other runtime state can still survive repeated
calls on the same reactor. The SDK makes no isolation guarantee for live reuse.
