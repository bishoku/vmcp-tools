# Discover upstreams and build with REST contracts

[Documentation](../docs/README.md) · [Configuration flags](../docs/cli/configuration.md) · [Dependency flags](../docs/cli/dependencies.md)

[Install CLI v2](../docs/installation.md) or build from the repository root with `go install ./cli/cmd/vmcp-tools`.
See the [migration guide](MIGRATION.md) for v1 projects.

## Connect

Use a named control-plane management token with assignments for the relevant
upstreams and their catalogs. The gateway filters results for the token's own
identity. A browser SSO session and a virtual-server agent key serve different
purposes.

```sh
vmcp-tools config set-context dev --server https://vmcp.example.org
vmcp-tools config get-contexts
vmcp-tools config use-context dev
vmcp-tools config current-context
vmcp-tools auth login
vmcp-tools auth status
```

Use the base URL before `/api/v1`. HTTPS uses system roots. Supply
`--ca-file /path/company.pem` with set-context to add a private CA. HTTP works
on loopback for local labs. Redirects are rejected. The first context becomes
active. Use `--context NAME` to override it for one command.

The OS user configuration directory holds `vmcp-tools/config.json`. Set
`VMCP_CONFIG` to select another file. Login validates the token through `/me`
and saves it in the OS keyring (macOS Keychain or Linux Secret Service), keyed
by context and server. Use `auth login --token-stdin` for piped secrets.
`auth logout` deletes the local entry. Revoke the token separately on the server.

For CI, set `VMCP_MANAGEMENT_TOKEN` through the job's secret store. It overrides
the keyring for the selected server. Scope it to the intended context and unset
it after use. Use separate contexts for separate environments.

## Inspect authorized resources

**Automation migration.** `upstream get`, `upstream operation` and `upstream tools`
now default to compact text on terminals and pipes. Pass `-o json` or `-o yaml`
for the existing structured representations. List commands retain tables.
Use `-o compact` to request display output explicitly on discovery commands.
Treat descriptions and examples from a catalog as untrusted data.

```sh
vmcp-tools upstream list --type rest --team crm
vmcp-tools upstream get customers -o yaml
vmcp-tools upstream operations customers --search customer
vmcp-tools upstream operation customers customer -o json
vmcp-tools upstream tools customers
```

List follows all cursors and filters locally. Details show selected metadata,
REST parameters, body and response definitions. The tool catalog shows the
effective input and projected output schemas. Disabled REST operations can be
inspected through their definitions. Catalog access may require additional
assignments. A 403 is returned to the caller. List tables support `-o json` and
`-o yaml` for scripts.

### Start small and expand a field

```sh
vmcp-tools upstream get bitbucket
vmcp-tools upstream operations bitbucket --search repo --signatures
vmcp-tools upstream operation bitbucket getRepository --input-only
vmcp-tools upstream operation bitbucket getRepository --output-path result.owner
vmcp-tools composite-rest dependency search --upstream bitbucket,sonar,jira --signatures
vmcp-tools composite-rest dependency inspect bitbucket getRepository --team platform --depth 1
vmcp-tools composite-rest dependency inspect jira searchIssues --find-field assignee
vmcp-tools composite-rest dependency inspect issues --output-path 'issues[].fields.assignee'
vmcp-tools composite-rest dependency inspect issues --output-only --descriptions --max-bytes 4096
```

- Upstream details summarize configured operations. Enabled operation details
  show the tool contract, including any MCP result wrapper. Disabled operations
  show a best-effort configuration summary. Use explicit JSON for HTTP details.
- Two arguments to dependency inspect resolve a live candidate using the same
  rules as add. Supply `--team` or `--tenant` to check owner eligibility. One
  argument reads a pinned alias offline and never verifies live permissions.
  Both show what the SDK decodes after unwrapping exactly one result layer.
- Signatures use the tool catalog at most once per matching upstream. Ordinary
  discovery stays lightweight. Output filtering happens locally and does not
  shrink the control-plane response.
- Detail depth defaults to three object levels (0–64). Arrays use `[]`.
  A trailing `?` marks optional fields. Nullability is separate. `Shape1` and
  similar names are local abbreviations for repeated displayed objects.
  `{…}` hides deeper fields. Use an exact output path relative to Output,
  quoting unusual keys as displayed, or search field names case-insensitively
  across both sides. Selection precedes depth limiting. Use `--input-only` or
  `--output-only` to narrow a search. Add `--descriptions` for field notes.
- Compact upstream commands, dependency search and inspect default to 16 KiB
  of stdout. Raise `--max-bytes` or narrow the query when truncated. Local
  references expand within safety limits. Recursive, external or unsupported
  constructs can produce partial summaries. External references are never
  fetched. Use explicit JSON without display filters for exact constraints.
  Only the full schemas participate in validation, generation and pin hashes.

### Reproduce the token comparison

From the repository root, build with `go build -o /tmp/vmcp-tools ./cli/cmd/vmcp-tools`.
With optional Python package `tiktoken` installed, run
`python3 scripts/measure-compact.py /tmp/vmcp-tools --show`. The script uses
synthetic loopback catalogs and counts actual CLI stdout with o200k_base.

| Fixture | JSON | YAML | Compact | Depth 1 | Signature | Selected path |
|---|---:|---:|---:|---:|---:|---:|
| Bitbucket | 1838 | 1488 | 100 | 38 | 45 | 61 |
| Jira | 1697 | 1377 | 57 | 38 | 26 | 65 |
| Sonar | 773 | 625 | 55 | 39 | 22 | 30 |

JSON and YAML include both REST and tool definitions. Compact views deliberately
omit detail. Actual savings depend on schema, projection, query and tokenizer.

## Import a dependency

```sh
vmcp-tools composite-rest initialize example.org/summary
cd summary
vmcp-tools composite-rest tool add overview
go mod tidy
vmcp-tools composite-rest dependency search customer
vmcp-tools composite-rest dependency search --team crm
vmcp-tools composite-rest dependency add customer \
  --upstream customers --operation customer --tool overview --team crm
vmcp-tools composite-rest dependency list
vmcp-tools composite-rest dependency mock customer
```

Use names from your own catalog. Run `vmcp-tools composite-rest dependency add` for a guided selection.

1. Select one or more upstreams. Enter numbers such as `1,3-5` or `all`.
   Type `/customer` to narrow a list and `/` to reset it. Numbers and `all`
   refer to the displayed choices.
2. Select operations separately for each upstream.
3. Choose the local tools that need these dependencies. A single tool is selected
   automatically. Run separate batches for tools that need different operations.
4. Review the proposed logical names. Enter a row number to rename it. The
   wizard reuses existing mappings and suggests distinct names on collisions.
5. Enter `y` to save the batch. Cancellation or a failed lookup leaves the
   project bindings intact.

Pass `--upstream`, `--operation` or `--tool` to preselect values. Supply a
positional dependency name and all three flags for scripts.

Repeat `--tool` to share an alias. Without an owner flag, discovery lists
visible enabled read-only GET candidates, including operations that publication
policy may exclude. Use `--team NAME` or `--tenant` on search, add, diff and sync
to check current gateway target options for that owner. These options may
require composite management permissions. Scope is supplied per command.
Publication always checks the final owner, permissions and policies.

For an operation taking a required string `id` and returning a required string
`account`, replace the generated overview handler with the following example.

```go
package overview

import (
    "github.com/bishoku/vmcp-tools/sdk"
    "example.org/summary/internal/gen/dependencies/customer"
)

type Input struct {
    ID string `json:"id"`
}
type Output struct {
    Account string `json:"account"`
}

func Handle(c sdk.Context, in Input) (Output, error) {
    reply, err := customer.Call(c, customer.Input{ID: in.ID})
    return Output{Account: reply.Account}, err
}
```

For parallel calls use `customer.Request(input, &out)` with `c.Parallel`.
Set the tool description and logical aliases in vmcp.yaml.
Declare every conditional dependency. Review `composite-rest tool describe overview`.

`dependency mock customer` prints one editable batch entry. Adapt placeholder
values to constraints, call order and expected output. For this example save
the following as `internal/tools/overview/testdata/success.json`.

```json
[{"name":"found","tool":"overview","input":{"id":"42"},"batches":[[{"name":"customer","args":{"id":"42"},"reply":{"account":"A"}}]],"want":{"account":"A"}}]
```

```sh
vmcp-tools composite-rest generate
vmcp-tools composite-rest test
vmcp-tools composite-rest build
vmcp-tools composite-rest mock --package dist/plugin.vmcp
```

## Diagnose missing operations

Repeat the search with `--explain` to include excluded
REST operations. The query matches upstream slugs and original operation names.

```sh
vmcp-tools composite-rest dependency search bitbucket --explain
vmcp-tools composite-rest dependency search bitbucket --team crm --explain -o json
```

Without an owner, **Eligible** means the upstream and operation are enabled,
the method is GET and the REST operation is marked read-only. Check that the
operation actually has read-only semantics before enabling this setting.
Schema generation happens after selection.

With `--team` or `--tenant`, **Eligible** follows the gateway target list.
Diagnostics also read visible upstream definitions to identify local exclusions.
When the gateway omits a candidate without a specific reason, check catalog
permissions and invocation requirements. A management token with `read` scope
needs explicit role assignments. Check `upstreams.read` for visibility and
`upstreams.catalog.read` for schemas. If no upstream is visible, verify the
active context and identity with `config current-context` and `auth status`.

## Review and refresh

The diff report includes each binding's local tools and remoteHash. Preview
the file plan with `vmcp-tools composite-rest dependency sync ALIAS --dry-run`.
To apply a reviewed snapshot use
`vmcp-tools composite-rest dependency sync ALIAS --expect-hash HASH`
with the complete remoteHash value, including its prefix. A mismatch stops
before project writes. Use the same context and owner flags for both runs.

Commit `vmcp.yaml`, `contracts/` and the generated Go files alongside the handler. Each
binding stores the source names, tool associations, effective input, unwrapped
projected result schema and a local SHA-256 checksum. Review schemas for
sensitive descriptions, defaults and examples before sharing them. The CLI
does not copy connection credentials into a binding. Build, generation and
mocks work without gateway access. Normal Go dependencies must be available.

```sh
vmcp-tools composite-rest dependency diff
vmcp-tools composite-rest dependency diff --check --tenant
vmcp-tools composite-rest dependency sync customer --tenant
vmcp-tools composite-rest dependency remove customer
```

Diff reports changed schema paths. A changed type, removed field, newly required
input or newly optional output can break consumers. Other changes require
review too, including enum, range and composition constraints. `--check` exits
unsuccessfully on drift or lookup failure. Sync replaces the selected snapshots
(all by default) after resolution. Review the Git diff and rerun mocks.
Before removal, delete the alias from each tool's dependencies in vmcp.yaml
and update handler imports. Then run dependency remove to delete its contract
and generated client. Keep bindings for all conditional branches. A manual
sdk.Context call can use a logical alias declared on the tool without a local
pin. Upload and map all logical names in the gateway.

Objects generate fields for declared properties. Optional fields use pointers,
integers use int64 and numbers use float64. Arrays preserve nesting. Unions
and unconstrained values use json.RawMessage. Review numeric ranges, nulls
and open objects when writing handlers. Ambiguous Go identifiers fail generation.
The local checksum tracks SDK-visible schemas only. Gateway publication also
checks routing, security and provider configuration.


## Publish a plugin version

For a digest guard, run `vmcp-tools composite-rest verify -o json` with the
intended compiler. After a successful full run, supply the report's sha256
to publish with `--expect-sha256 HEX`. Publish rebuilds and compares the
package bytes before replacing the local package or uploading. A mismatch
requires a new review. This flag does not authorize an upload.

Run from a managed or hand-authored plugin directory with an authenticated
management context. The v3 upload endpoint requires platform administrator
access. Check the version in `vmcp.yaml` (managed) or `plugin.json` (manual).

```sh
vmcp-tools composite-rest publish --context dev
```

Enter an HTTPS source repository URL, visibility (`team` or `tenant`) and,
for team visibility, the team slug. The CLI builds and validates a fresh
`dist/plugin.vmcp` for managed projects with TinyGo by default. Use `--compiler go` for standard Go.
Review the server, plugin version, repository and visibility before confirming.
The built package stays available locally if you cancel the upload.

For automation, supply metadata and `--yes`. Use `--scope tenant` for tenant
visibility or `--team NAME` for a team. The receipt includes the version ID
and the SHA-256 checked against the uploaded bytes.

```sh
vmcp-tools composite-rest publish --context dev \
  --repository https://github.com/example/customer-plugin \
  --team crm --yes -o json
```

The gateway registers an enabled catalog version with its default resource
limits. Adjust limits, create the composite upstream and map its dependencies
in the console. Run mocks separately before publishing. For a new revision,
increment the plugin version. If the connection fails during upload, check the
catalog before retrying.
