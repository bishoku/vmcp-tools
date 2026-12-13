---
name: vmcp-verify
description: Test, debug, package or explicitly publish a vMCP Composite REST plugin. Use after editing handlers or dependencies, when reviewing schema drift, writing tool fixtures, or diagnosing TinyGo and gateway compatibility.
---

# Verify and deliver a Composite REST plugin

Run from the directory containing `vmcp.yaml`. Inspect local changes first.
Preserve existing scenarios and the project's SDK version. Use the
[composition skill](../vmcp-compose/SKILL.md) when operations or mappings need changes.

Review the [SDK guide](../vmcp-sdk/SKILL.md) for native test doubles.
Use `vmcp-tools composite-rest dependency inspect ALIAS` for focused offline
checks. Use explicit `-o json` for machine comparisons and full constraints.

## Focus the review

Start with `vmcp-tools composite-rest status --tool NAME -o json` for the package,
fixtures, aliases and diagnostics. Omit the tool flag to inspect all tools.
Use `--non-interactive` for automation. Preview edits with `generate --diff`,
`tool remove NAME --dry-run` and `dependency sync ALIAS --dry-run`. When syncing
after review, pass `--expect-hash` with the selected remoteHash.

## Check the actual contract

- Format the Go files you edited. Run `go mod tidy` in a fresh project or
  after dependency edits. Review module changes.
- Run `vmcp-tools composite-rest generate` and inspect
  `vmcp-tools composite-rest tool describe TOOL` for each changed tool.
  Compare JSON names, required fields, types, descriptions and every logical
  dependency with the request. Review the diff for changes to unrelated tools.
- For requested live verification, use
  `vmcp-tools composite-rest dependency diff --check` with the intended context
  and owner flags. Inspect drift before using `dependency sync ALIAS`, which
  replaces the pin and regenerates helpers. Recheck code and tests after sync.
  A local checksum covers visible schemas. Gateway policy can change independently.

## Exercise behavior

Write native Go tests for transformations, errors and conditional paths.
Inject an `sdk.Context{Batch: ...}` callback accepting `[]sdk.Request` and
returning `([]json.RawMessage, error)` to check arguments, simulate failures
and verify skipped calls. Include meaningful zeroes, missing data, bounds and
repeated calls with different inputs where relevant.

Use `vmcp-tools composite-rest dependency mock ALIAS` for a draft batch entry.
Replace placeholders with synthetic values that satisfy the actual contract.
Replace the starter in internal/tools/<package>/testdata/success.json. Each file holds one scenario or an array. Each scenario has name, input, batches and want. The directory identifies the tool.
Separate sequential calls into successive batches. Put parallel calls in
one batch in submission order. Use logical aliases and projected replies.
Set `want` to the handler's JSON value before the gateway adds its MCP wrapper.
See the [worked fixture](../vmcp-compose/references/repository-overview.md).

List scenarios with `vmcp-tools composite-rest mock --list`. Use `mock --lint`
to catch schema errors before compiling. Unpinned REST replies remain unchecked.

## Verify the project

From the project root, after intentional regeneration, run

```sh
vmcp-tools composite-rest mock --list -o json
vmcp-tools composite-rest mock --lint -o json
vmcp-tools composite-rest verify --require-tests --non-interactive -o json
```

Use `doctor` with the selected compiler for environment failures. Never
start `mock --watch` in an unattended task unless requested. A failing
verification can include a digest. Check the exit code and require every
stage to pass before treating that digest as verified. Preserve stderr when
output is missing. Report the failed stage and distinguish skipped stages.

## Build and test the artifact

The verification command checks generated
Go, runs native tests and exercises a temporary validated package. Check the
exit status and all stages before using its sha256. Omit --require-tests only
when missing tests are acceptable and report any warnings. Use --tool NAME
during iteration and run all tools before delivery. To retain a package in
dist, use the individual commands below.

The default build needs Go, TinyGo and wasm-opt on PATH. Once modules and
toolchains are available, these checks can run offline. Stop on failure and
fix the cause before using the artifact. An older package may still exist.

```sh
vmcp-tools composite-rest build
vmcp-tools composite-rest validate
vmcp-tools composite-rest mock --package dist/plugin.vmcp
```

If TinyGo fails, report the failing dependency or toolchain. The explicit
`--compiler go` alternative has different compatibility and size characteristics.
Identify which compiler actually passed. Distinguish native tests, packaged
mock execution and any live gateway verification in the handoff.

## Publish only when requested

Confirm the intended context, HTTPS repository URL, visibility, team if applicable,
and plugin version. Reuse explicit user choices. Resolve missing release details
before uploading. Managed versions live in `vmcp.yaml`. Use a fresh version
when replacing a published package. Keep credentials in the management context.

```sh
vmcp-tools composite-rest publish --context dev --repository https://example.org/team/plugin --team crm
```

Replace the example values. Use `--scope tenant` only for intended tenant-wide
visibility. For authorized noninteractive uploads with all details supplied,
pass `--non-interactive --yes` only with explicit upload authorization. Publish rebuilds the package. Use the same compiler and inputs
as the tested build and pass `--expect-sha256` with the successful verification digest to stop before upload on a mismatch. On an uncertain upload, inspect the catalog before retrying.

Report the version ID and digest if uploaded. Include a mapping from each tool
and logical dependency to its intended upstream and original operation. The
operator still selects the catalog version, binds dependencies, enables the
composite upstream and exposes tools through a virtual server. State which
steps and tests remain, including any missing permissions or unresolved inputs.


See [native test selection](references/native-tests.md) and
[WASM mock selection](references/wasm-mocks.md). Run the full suite at the
project root before delivery. Commit generated Go and contracts together.
