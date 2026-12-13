# How a Composite REST plugin works

[Documentation](README.md) · [Configuration](reference/vmcp-yaml.md)

One plugin package can expose several tools. Each tool has a Go handler and JSON input and output schemas. Its handler calls named REST dependencies through the SDK. The gateway provides the actual routing and credentials.

```text
Caller → gateway → overview.Handle
                       ├─ repository(slug) → project keys
                       └─ parallel batch
                            ├─ quality(sonarKey)
                            └─ issues(jiraKey)
                  ← combined tool output
```

| Term | Example | Where to look |
|---|---|---|
| Tool | `overview` | `tools.overview` and its handler package |
| Logical alias | `quality` | Tool's declared dependency list and SDK call |
| Catalog target | `sonar / getGate` | Upstream and operation on the management server |
| Pin | Snapshot of projected input, output and checksum | `contracts/quality.json` |
| Client | Typed Go inputs and call helpers | `internal/gen/dependencies/quality` |
| Fixture | Caller input, expected calls and replies, expected output | Tool's `testdata/*.json` |
| Artifact | Manifest and WASM reactor | `dist/plugin.vmcp` |

An alias can be declared without a pin for direct SDK calls. Importing a contract adds typed helpers and enables schema checks on mock replies. Neither route creates a gateway mapping automatically.

[Local verification](guides/ci-cd.md) exercises native logic and compiled WASM. [Publication](../cli/MANAGEMENT.md#publish-a-plugin-version) uploads a catalog version. An operator then binds dependencies, configures the composite upstream and exposes the tools on a virtual server.

## Which commands change files?

The table describes managed projects. Use the [CLI reference](cli/index.md) for exact syntax. Review both tracked and untracked files with Git.

| Command under `vmcp-tools composite-rest` | Effect |
|---|---|
| `initialize` | Creates a new directory with the Go module, project configuration and agent guides |
| `agents init` | Adds missing files. With `--update`, also refreshes recognized unmodified guides. Preview with `--dry-run` |
| `tool add`, `tool remove` | Creates or archives a package and updates configuration and generated output. Preview removal with `--dry-run` |
| `dependency add`, `sync`, `remove` | Updates local pins, clients and project files. Sync accepts `--dry-run` |
| `generate` | Updates generated Go and dist/plugin.json. Both `--check` and `--diff` inspect without writing |
| `check`, `test`, source `mock` | Refreshes generated files first. Native tests can themselves write files |
| `status`, `doctor`, `tool list`, `tool describe`, `validate`, `mock --list`, `mock --lint`, `mock --package` | Inspects existing inputs without regenerating the managed project |
| `verify`, `mock --watch` | Requires current generated Go and builds in a temporary directory |
| `build` | Refreshes generated files and replaces binary output in dist. Old binaries may be removed even on failure |
| `publish` | Rebuilds and writes a local package, then uploads on confirmation. An expected digest guards package replacement and upload |

Local commands may still populate Go caches. Catalog operations use the selected management context. Keep live credentials separate from verification jobs.
