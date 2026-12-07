# vmcp-tools

Go SDK and CLI for [vMCP](https://github.com/bishoku/vmcp) Composite REST plugins.
Build several tools into one WASM package, test it with mock REST responses and
upload the checked package through the admin console or the CLI.

The SDK uses root tags such as `v1.0.0`. The CLI uses separate tags such as
[`cli/v1.3.0`](https://github.com/bishoku/vmcp-tools/releases/tag/cli/v1.3.0).
Use the bare version in Go commands. Existing SDK imports and project pins
stay valid. See [release procedures](RELEASING.md) for workspace testing.

## Inspect vMCP and import REST contracts

The [management guide](cli/MANAGEMENT.md) covers building the CLI,
connecting to a control plane, discovering authorized operations and generating
typed Go calls and mock entries. Select several operations across providers
with `composite-rest dependency add`. Build and upload a checked catalog version
with `composite-rest publish`. Use `composite-rest dependency diff --check`
to detect drift in CI.

## Create a plugin

Install the CLI with Go 1.27.4 or later. Put the Go binary directory on PATH.
The CLI defaults to TinyGo with wasm-opt. Pass `--compiler go` for standard Go.

```sh
go install github.com/bishoku/vmcp-tools/cli/cmd/vmcp-tools@v1.3.0
vmcp-tools composite-rest initialize example.org/customers
cd customers
go mod tidy
vmcp-tools composite-rest tool add lookup
```

Omit the module or tool name to be prompted. The final module segment names
the directory unless you supply a second argument. The WASI package stays
`main`. Development builds use the published SDK v1.0.0 by default.

Replace the stub in `tool_lookup_handler.go` with a handler like this.

```go
package main

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
    ID string `json:"id" description:"Customer identifier."`
}
type Output struct {
    Name string `json:"name" description:"Display name"`
}

// @description Look up a customer.
func handle_lookup(c sdk.Context, in Input) (Output, error) {
    var out Output
    err := c.Call("customer", in, &out)
    return out, err
}
```

```sh
vmcp-tools composite-rest generate
vmcp-tools composite-rest tool list
vmcp-tools composite-rest tool describe lookup
vmcp-tools composite-rest test
vmcp-tools composite-rest build --compiler go
vmcp-tools composite-rest validate plugin.vmcp
```

Run project commands at the project root. Use `--help` at any level or
`vmcp-tools completion --help` for shell setup. To retire a handler, run
`vmcp-tools composite-rest tool remove lookup`. Restore the archived
`.go.removed` file by dropping the final suffix and regenerating.

### Coding agents in plugin projects

`composite-rest initialize` includes repository-local instructions.
Open the plugin directory as the agent
workspace and commit the guides alongside the project.

For a project that already has `vmcp.json`, run these commands from its root.

```sh
vmcp-tools composite-rest agents init --dry-run
vmcp-tools composite-rest agents init
vmcp-tools composite-rest agents init --update --dry-run
vmcp-tools composite-rest agents init --update
vmcp-tools composite-rest agents show AGENT.md
```

Plain init adds missing files. Use `--update` to also refresh unchanged CLI v1.3.0 templates. Both modes preserve custom instructions. When a file differs,
use `agents show PATH` to review the bundled instructions and merge relevant
parts yourself. Keep links from existing agent entry files to `AGENT.md`.

[AGENT.md](cli/internal/app/scaffold/AGENT.md) is the shared starting point.
Codex and Antigravity can follow `AGENTS.md`, Claude Code imports the guide
from `CLAUDE.md`, and GitHub Copilot gets a repository instruction under
`.github/`. The compose, [Go SDK](cli/internal/app/scaffold/.agents/skills/vmcp-sdk/SKILL.md) and verification skills live in `.agents/skills/`. Agents can read the linked
files directly even when automatic skill loading is unavailable.

Try a request like this after configuring a management context.

> Build a repository overview tool using Bitbucket, Sonar and Jira. Accept a
> repository slug and return repository, qualityGate and openIssues. Inspect
> the available operations first. Ask me about unresolved project mappings
> or failure behavior. Implement and test the tool locally.

The [worked example](cli/internal/app/scaffold/.agents/skills/vmcp-compose/references/repository-overview.md)
uses synthetic operations. The CLI tests compile its handler and exercise its
mock against a WASM package. Actual projects use their own catalog contracts.

### Inspect contracts with less context

Upstream details now default to compact text, including when piped. **Update
scripts that parse the previous default to pass `-o json`**. Explicit JSON and
YAML retain their existing shapes.

```sh
vmcp-tools composite-rest dependency search --upstream bitbucket,sonar,jira --signatures
vmcp-tools composite-rest dependency inspect bitbucket getRepository --depth 1
vmcp-tools composite-rest dependency inspect repository --output-path owner
```

The last command uses a pinned local alias offline. See [catalog discovery](cli/MANAGEMENT.md#inspect-authorized-resources)
for field selection, limits and measured token counts.

### Generated files

For existing hand-written c1 projects without vmcp.json, test, check, build and mock keep the existing manifest and exports. Generation and tool editing require a managed project.

Edit the name and version in `vmcp.json`. The CLI rewrites `plugin.json`
and `generated_wasip1.go` on generation, tool commands, test, check, build
and source-based mock. Use `go generate` after editing when using Go directly.
An empty project is a draft. ABI c1 requires a tool and at least one dependency
per tool before packaging. Add your own scenarios to the empty `mock.json`.

Keep each generated filename and handler name. Local struct names can change.
Only handler comment lines marked `@description` become public tool text.
Repeat the annotation for multiple lines. An empty or missing annotation omits
the description. Ordinary handler comments stay private to the source.
Only non-empty `description` struct tags describe input and output fields.
Field comments are ignored. JSON tags control names, ignored fields
and optionality (`omitempty` or `omitzero`). Use plain local structs, scalar
fields and arrays or slices. Supply non-null values for present pointers and
slices. Imported types, custom marshaling and build-specific schema variants
are outside the generator's supported subset.

The generator reads literal names in direct `Call` and explicit `sdk.Request`
literals in the handler body. For helpers, constants or dynamic calls, add
a handler comment such as `// @depends customer orders`. Declare every possible
logical name. Review inferred names with `tool describe`.

Optionally document intended gateway bindings in `vmcp.json`.

```json
{"name":"customers","version":"0.1.0","bindings":{"customer":{"upstream":"crm","operation":"getCustomer"}}}
```

Describe prints null for unknown mappings. Configure and verify actual
bindings separately in the gateway. Local generation and builds use saved contracts. Online discovery uses management credentials.

| Component | v1.0.0 compatibility |
|---|---|
| Go API | `github.com/bishoku/vmcp-tools/sdk` |
| Host | vMCP v3 with embedded Composite REST enabled |
| Package | ABI `c1`, per-tool dependencies, checked source profile, reset export |
| Compiler | TinyGo by default, standard Go with `--compiler go` |
| Plugin version | Chosen by the plugin author independently of the SDK version |

See the [release notes](cli/release-notes/v1.3.0.md) and [Apache 2.0 license](LICENSE).

## Prebuilt CLI archives

When a release includes binaries, choose `darwin` for macOS or `linux` and
`arm64` or `amd64` for the CPU. Download the archive, `SHA256SUMS` and
`SHA256SUMS.sigstore.json` from the same release into an empty directory.
Wait for all three files. The signed manifest covers every archive.

Verify the Apple Silicon download with Cosign 3. For a manual backfill from main, use refs/heads/main only after confirming the publishing run.

```sh
set -eu
tag=v1.3.0
ref=refs/tags/cli/$tag
archive="vmcp-tools_${tag}_darwin_arm64.tar.gz"
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity "https://github.com/bishoku/vmcp-tools/.github/workflows/release.yml@$ref" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
awk -v file="$archive" '$2 == file {print; found=1} END {exit !found}' SHA256SUMS > selected.sha256
shasum -a 256 -c selected.sha256
tar -xzf "$archive"
./vmcp-tools version
```

Put the verified executable on PATH. The archive also contains the source
revision and license. The signature authenticates the release manifest.
It does not provide Apple notarization or sign plugins. Building plugins
still needs the compiler toolchain. Go installation remains available
independently of archive publication.

## Multiple tools in one WASM module

One package version contains one reactor and one or more named tools. See
[plugin.json](cli/internal/app/testdata/reactor/plugin.json) and
[the Go exports](cli/internal/app/testdata/reactor/entry_wasip1.go). For each tool,
the generator writes its name, dependencies and schemas to the `c1` manifest
and exports a zero-argument function named `vmcp_tool_<name>`
that calls `sdk.Run(handler)`. The handler returns the value inside `result`.
The host supplies the wrapper. Build checks the named exports against the
manifest. Each mock scenario selects its handler with `tool` and expects the
raw handler value in `want`. The caller cannot route by adding a field to input.

The integration test fixture exposes `overview` and `account`. Only the former can request risk.
Both ship together. To upgrade a legacy `c0` package, move dependencies into
each tool, add schemas, rename the export, update fixtures and bump the package
version. The low-level exchange import remains `vmcp_c0.exchange`.

The overview handler looks up an account, requests orders and payments together, then requests risk only for an overdue balance. Implement the typed handler using `sdk.Context.Call` and `Parallel`. The host maps logical names to targets. Batch results follow request order. The native test supplies a mock batch function. The WASI entry point uses the host import.

Build produces a single JSON file containing the manifest and base64 WASM reactor. Validate checks the package envelope, ABI names and module shape locally. It cannot establish origin, grant access or enforce deployment limits. The vMCP v3 admin API accepts this package.

## Test compiled plugins locally

`vmcp-tools composite-rest test` runs native Go tests. Run `vmcp-tools composite-rest mock` during development
to compile the current sources with TinyGo and execute the real WASI reactor.
The temporary build leaves any existing plugin.vmcp untouched. Compiler errors,
traps and mismatches fail the command. Use synthetic data because mismatch
diagnostics can print arguments and results.

```sh
vmcp-tools composite-rest mock --fixtures mock.json
vmcp-tools composite-rest mock --compiler go
vmcp-tools composite-rest mock --package plugin.vmcp --fixtures mock.json
```

The last command tests the exact upload bytes without a compiler. The generated
[mock.json](cli/internal/app/testdata/reactor/mock.json) exercises both branches. Each
scenario has a name, input, ordered batches and expected final JSON in want.
Each batch lists the logical name, args and projected reply of each call in
submission order. Missing, extra or undeclared calls fail. Object key order
is ignored. Numeric tokens must match exactly, including large IDs.

The runner compiles once, probes reset on a disposable instance and reuses
one instance across cases. It shares the gateway exchange implementation and allows no live service calls.
Local limits are 5 seconds per case, 64 MiB linear memory, 64 calls, 256 KiB
per message and 16 MiB total exchange traffic. Fixtures exercise plugin logic.
Gateway authorization, HTTP mapping, scheduling, deployment limits and pooled
state need separate integration tests.

## Compatibility

The canonical contract lives in the vMCP repository under `core/internal/plugincontract`. This repository pins a copy under `internal/contract`. Update both together when changing the ABI. The vMCP CI builds and exercises the generated package against the host. The SDK has no host runtime dependency.

Only when testing unpublished SDK changes, run
`go mod edit -replace=github.com/bishoku/vmcp-tools=/absolute/path/to/vmcp-tools`
in the generated project before `go mod tidy`.
See [release verification](RELEASING.md) for the clean installation test.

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
vmcp-tools composite-rest validate plugin.vmcp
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
on an artifact. A failed build can leave an older output on disk. Only use
the output of a successful build. Upload requires ABI c1, the source declaration and a correctly typed reset export.
Existing packages that satisfy these requirements can be reused.

The SDK invalidates copies of the host callback on handler return, including
saved Batch functions. This protects the callback lifetime only. Pooled
instances can retain data in guest code or dependencies. Do not deploy plugins that require
separate guest state for each request.

## Compiler selection

TinyGo is the default for check, mock and build. Install TinyGo and wasm-opt on
PATH or select standard Go explicitly with `--compiler go`. There is no automatic fallback. The example was tested with [TinyGo 0.45.0](https://github.com/tinygo-org/tinygo/releases/tag/v0.45.0),
Go 1.27.4 and Binaryen 134.a. No compiler is needed on the gateway.

```sh
vmcp-tools composite-rest check
vmcp-tools composite-rest build
vmcp-tools composite-rest validate plugin.vmcp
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
