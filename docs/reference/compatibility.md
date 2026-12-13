# Compatibility and execution model

[Documentation](../README.md) · [Verify and build](../cli/verification.md)

| Component | v1.0.0 compatibility |
|---|---|
| Go API | `github.com/bishoku/vmcp-tools/sdk` |
| Host | vMCP v3 with embedded Composite REST enabled |
| Package | ABI `c1`, per-tool dependencies, checked source profile, reset export |
| Compiler | TinyGo by default, standard Go with `--compiler go` |
| Plugin version | Chosen by the plugin author independently of the SDK version |

## Multiple tools in one WASM module

One package version contains one reactor and one or more named tools. See
[plugin.json](../../cli/internal/app/testdata/reactor/plugin.json) and
[the Go exports](../../cli/internal/app/testdata/reactor/entry_wasip1.go). For each tool,
the generator writes its name, dependencies and schemas to the `c1` manifest
and exports a zero-argument function named `vmcp_tool_<name>`
that calls `sdk.Run(handler)`. The handler returns the value inside `result`.
The host supplies the wrapper. Build checks the named exports against the
manifest. Each standalone fixture selects its handler with `tool` and expects the
raw handler value in `want`. The caller cannot route by adding a field to input.

The integration test fixture exposes `overview` and `account`. Only the former can request risk.
Both ship together. To upgrade a legacy `c0` package, move dependencies into
each tool, add schemas, rename the export, update fixtures and bump the package
version. The low-level exchange import remains `vmcp_c0.exchange`.

The overview handler looks up an account, requests orders and payments together, then requests risk only for an overdue balance. Implement the typed handler using `sdk.Context.Call` and `Parallel`. The host maps logical names to targets. Batch results follow request order. The native test supplies a mock batch function. The WASI entry point uses the host import.

Build produces a single JSON file containing the manifest and base64 WASM reactor. Validate checks the package envelope, ABI names and module shape locally. It cannot establish origin, grant access or enforce deployment limits. The vMCP v3 admin API accepts this package.

## Compatibility

The canonical contract lives in the vMCP repository under `core/internal/plugincontract`. This repository pins a copy under `internal/contract`. Update both together when changing the ABI. The vMCP CI builds and exercises the generated package against the host. The SDK has no host runtime dependency.

Only when testing unpublished SDK changes, run
`go mod edit -replace=github.com/bishoku/vmcp-tools=/absolute/path/to/vmcp-tools`
in the generated project before `go mod tidy`.
See [release verification](../../RELEASING.md) for the clean installation test.

## Standard Go package optimization

With --compiler go the CLI coalesces nearby active data segments in freshly linked Go
reactors. This trades some package size for less work on every instantiation.
Only disjoint constant offsets in private zero-initialized Go memory are eligible.
The transform preserves other sections and skips unsupported layouts, including
modules with a data count section. Padding is bounded. Use `build --compiler go --raw` to keep
the original linker output for comparison. Existing packages need rebuilding
to benefit. Package bytes change, so publish a new version when replacing one.

The SDK serializes access to a fixed exchange buffer and copies only the reply
length before clearing it. This reduces guest allocation pressure. Plugin
globals, retained objects and other runtime state can still survive repeated
calls on the same reactor. The SDK makes no isolation guarantee for live reuse.

## Clocks, randomness and waits

Mock and the matching v3 gateway use the same WASI host configuration.
`random_get` reads secure bytes from the host. Use `crypto/rand` when a
value must be unpredictable. Wall time follows the host clock. Monotonic
time measures elapsed intervals. Relative sleeps count against the active
deadline and wake on cancellation. Keep reset short, including any waits.

Initialization allows up to three seconds and reset allows 100 ms. Mock
allows five seconds per scenario. Gateway invocation limits depend on the
uploaded version. Mock still compares results exactly. For repeatable
fixtures, supply business dates or IDs as inputs or mock provider replies.
Never depend on a fixed clock or a repeated random sequence across instances.

Existing checked c1 packages need no ABI change. Retest time-sensitive code
after updating the CLI and gateway, including timeout paths. No environment,
mounted filesystem or direct network access is added.

## Required stateless source check

Build and source-based mock always check the selected target. Remove the old
`--pooled` flag from build scripts. For a reviewed stateless plugin, run

```sh
vmcp-tools composite-rest check
vmcp-tools composite-rest build
vmcp-tools composite-rest validate
```

The checked build always reruns the source check. It inspects Go files selected
by the WASI target dependency graph, including local replacement dependencies.
Package variables, init functions, go statements, unsafe imports, direct
WASM imports, linkname, assembly and binary objects fail this profile. Keep
request state local. Use constants, handler-local values and Context.Parallel.
Tests and files excluded by the target build are outside the check. Standard
library packages and the exact SDK package path are trusted exceptions.
Review replacements and the complete source tree before deployment.

Success records an unsigned sourceCheck declaration. It can be forged.
Validate checks package structure and ABI, and cannot repeat source checks
on an artifact. Managed builds clear prior binary outputs before compilation. Use the output of a successful build. Upload requires ABI c1, the source declaration and a correctly typed reset export.
Existing packages that satisfy these requirements can be reused.

The SDK invalidates copies of the host callback on handler return, including
saved Batch functions. This protects the callback lifetime only. Pooled
instances can retain data in guest code or dependencies. Do not deploy plugins that require
separate guest state for each request.

## Compiler selection

TinyGo is the default for check, source mock, verify, build and publish. Install TinyGo and wasm-opt on
PATH or select standard Go explicitly with `--compiler go`. There is no automatic fallback. The example was tested with [TinyGo 0.45.0](https://github.com/tinygo-org/tinygo/releases/tag/v0.45.0),
Go 1.27.5 and Binaryen 134.a. No compiler is needed on the gateway.

```sh
vmcp-tools composite-rest check
vmcp-tools composite-rest build
vmcp-tools composite-rest validate
```

The CLI invokes TinyGo's WASI
reactor build with debug information disabled. The Go linker segment rewrite
and `--raw` apply only to standard Go. Both compilers emit the same package
format. Source checks use the chosen compiler's target dependency list. The
unsigned declaration carries the same trust limitations for both compilers.

Native `test` still runs Go tests. Exercise the actual artifact against the
host, especially when using build tags, reflection or third-party libraries.
Switching toolchains changes the bytes. Use a new package version for release.
Set VMCP_TEST_TINYGO=1 to include the TinyGo-specific source selection test and
the optional TinyGo path in the sibling host's verification script.

### Reset and reuse in the embedded gateway

Generated exports include `vmcp_reset() i32`, which returns `sdk.Reset()`.
A zero result allows reuse after successful completion. The SDK revokes the
request context and clears its exchange buffer. This does not erase the guest
heap or make arbitrary global state safe. Keep all request state local.

After a disposable startup reset probe, `mock` runs scenarios in order on one instance,
including switches between tools, and calls reset without a request context
after each success. A trap, timeout or nonzero reset fails the run. Include
different customer inputs to catch unintended carryover. Reset runs with a 100 ms deadline.
Validation and upload only inspect signatures. Run mock to test actual behavior.
