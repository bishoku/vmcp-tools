# vmcp.yaml

[Documentation](../README.md) · [Project commands](../cli/project.md)

Use one YAML document. This example declares a logical alias for a direct SDK call. No network access or contract file is required.

```yaml
schemaVersion: 2
name: customers
version: 0.1.0
tools:
  lookup:
    description: Look up a customer.
    dependencies: [customer]
dependencies: {}
```

| Field | Meaning |
|---|---|
| `schemaVersion` | Required integer 2 for managed CLI v2 projects |
| `name`, `version` | Plugin identity and version string. Choose a new version before uploading changed bytes |
| `tools` | Map of exported tool names to tool settings. A new project starts with an empty map |
| `tools.NAME.description` | Public description for callers |
| `tools.NAME.package` | Optional normalized Go package directory under internal/tools. Must be unique |
| `tools.NAME.dependencies` | Unique logical names for every possible call. Each built tool requires at least one |
| `dependencies` | Required map of pinned aliases to upstream and operation. May be empty |

Names and versions start with an ASCII letter or digit and permit letters, digits, dots, underscores and hyphens up to 128 characters. Unknown keys fail loading. If two tool names normalize to the same package, choose distinct package identifiers and keep the directories consistent.

To pin the customer alias, run `vmcp-tools composite-rest dependency add customer --upstream customers --operation customer --tool lookup` with a matching catalog. The CLI replaces the empty top-level map with a mapping like this and saves the matching contract snapshot.

```yaml
dependencies:
  customer:
    upstream: customers
    operation: customer
```

Let the CLI create both the mapping and snapshot. Copying this fragment alone leaves a missing pin. See [contract drift](../guides/managing-contract-drift.md).

## Project layout and ownership

| Path | Workflow |
|---|---|
| vmcp.yaml | Edit version, tool descriptions, optional package names and every logical dependency, including conditional calls |
| internal/tools/PACKAGE | Implement Handle, define public types, add native tests and testdata fixtures |
| internal/DOMAIN | Share business logic and local models across packages as needed |
| contracts/ALIAS.json | Commit CLI-managed pinned schema, target and checksum |
| internal/gen/dependencies/PACKAGE | Commit generated Input, Output, Call and Request helpers |
| cmd/plugin | Commit main and generated WASI exports |
| dist | Ignored manifest, package and optional raw module from build --emit-wasm |

Start with `vmcp-tools composite-rest status`. Tool names default to lowercase
package directories with dots and hyphens mapped to underscores. Use the
optional tool package field for an explicit directory. Each package exports
`Handle(sdk.Context, Input) (Output, error)`. Keep schema types portable
across native Go, WASI and TinyGo. Local shared structs, scalar types, pointers,
arrays and slices are supported. Use explicit JSON tags, omitempty or omitzero
for optional fields and description tags for public field notes.

Run `vmcp-tools composite-rest generate` or `go generate ./...` after edits.
Use `generate --check` before build in CI to detect stale tracked Go sources.
The manifest under dist is recreated for builds. Configure actual upstream
bindings separately in the gateway.
