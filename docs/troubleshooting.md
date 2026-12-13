# Troubleshooting

[Documentation](README.md) · [Diagnostic codes](reference/diagnostics.md)

## A command or flag is missing

Run `command -v vmcp-tools` and `vmcp-tools version`. Verify, doctor and the lookup example require v2.0.1 or later. Check the exact subcommand with `--help`. Follow [installation](installation.md) to resolve multiple binaries. A project with vmcp.json requires [migration](../cli/MIGRATION.md).

## The toolchain check fails

Run `vmcp-tools composite-rest doctor`. TinyGo requires Go, tinygo and wasm-opt on PATH. To use standard Go, rerun doctor and verify with `--compiler go`. Keep the compiler consistent through publication. Check go.mod, module access and local replacements if imports fail.

## Generated Go is current but the tool will not build

`generate --check` compares tracked Go. A freshly scaffolded tool still needs a dependency, an implementation, native tests and meaningful fixtures. Run `status --tool NAME -o json` under `vmcp-tools composite-rest` and read diagnostics. For stateless failures see the [target source rules](reference/compatibility.md#required-stateless-source-check).

## A mock passes after a breaking edit

`mock --package dist/plugin.vmcp` uses an existing package. Run `vmcp-tools composite-rest verify --compiler go --require-tests` against current sources. Use `mock --list` to check the selected scope. Test and mock infer a tool when started inside its package. Verify defaults to the full project.

## No tests ran or the scenario is missing

Put a passing Go test in each tool package. A placeholder test file alone does not qualify. Check the file location, scenario name and ordered batches with [fixture examples](reference/mock-fixtures.md). Lint can pass while the actual result differs.

## A REST operation is missing

Confirm the selected context and identity with `vmcp-tools config current-context` and `vmcp-tools auth status`. Repeat discovery with the intended team or tenant and `dependency search --explain`. Review [visibility and owner scope](../cli/MANAGEMENT.md#diagnose-missing-operations).

## Sync or publish rejects a digest

For a remote contract hash, repeat [drift review](guides/managing-contract-drift.md). For package SHA-256, verify the same commit, compiler, module versions and inputs again. Never drop a digest guard just to get a successful upload. If an upload response was interrupted, check the catalog before retrying.
