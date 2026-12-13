# vmcp-tools documentation

Build a Go tool that combines REST calls, test it as a WASM plugin and publish a version to the vMCP catalog. These pages cover managed CLI v2 projects. The examples use features introduced in v2.0.1.

| I want to… | Start here |
|---|---|
| Try a working plugin without a server | [Getting started](getting-started.md) · [Installation](installation.md) |
| Understand tools, dependencies and the gateway | [Concepts](concepts.md) · [Compatibility](reference/compatibility.md) |
| Build a plugin from scratch | [Your first plugin](guides/your-first-plugin.md) · [Project configuration](reference/vmcp-yaml.md) |
| Connect to a catalog and combine services | [Connect](../cli/MANAGEMENT.md#connect) · [Compose multiple APIs](guides/composing-multiple-apis.md) |
| Test a failure or debug a scenario | [Error handling](guides/handling-errors.md) · [Mock fixtures](reference/mock-fixtures.md) |
| Review upstream changes | [Manage contract drift](guides/managing-contract-drift.md) |
| Automate verification and delivery | [CI/CD](guides/ci-cd.md) · [Publish a version](../cli/MANAGEMENT.md#publish-a-plugin-version) |
| Work with a coding agent | [Setup](agents/getting-started.md) · [Workflows](agents/workflows.md) · [Structured output](agents/structured-output.md) |
| Find a flag or interpret a failure | [CLI reference](cli/index.md) · [Diagnostic codes](reference/diagnostics.md) · [Troubleshooting](troubleshooting.md) |
| Upgrade an old project | [Migrate from v1](../cli/MIGRATION.md) |

## Maintaining these pages

Write task instructions in the guides. The [command reference](cli/index.md) comes from the same Cobra tree as the CLI. Update command help in Go and run the following from the repository root.

```sh
(cd cli && go run ./internal/docgen)
(cd cli && go run ./internal/docgen -check)
python3 -B scripts/check-docs.py
```

To run the quick start, first plugin and error handling examples in temporary directories, pass a freshly built CLI to the checker.

```sh
(cd cli && go build -o ../bin/vmcp-tools ./cmd/vmcp-tools)
python3 -B scripts/check-docs.py --cli bin/vmcp-tools
```

Commit the generated pages with command changes. Topic assignments live in [docgen](../cli/internal/docgen/main.go). When changing bundled agent files, register the previous released file hashes in [guide updates](../cli/internal/app/guide_updates.go) so existing projects can upgrade safely.
