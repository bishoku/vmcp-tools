# Discover upstreams and build with REST contracts

Install CLI v1.2.0 with
`go install github.com/bishoku/vmcp-tools/cli/cmd/vmcp-tools@v1.2.0`. From the repository root, build locally with
`(cd cli && GOWORK=off go install ./cmd/vmcp-tools)`. Put the Go bin directory
on PATH. Management queries work without Go or TinyGo once installed.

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
package main

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
    ID string `json:"id"`
}
type Output struct {
    Account string `json:"account"`
}

// @description Find the billing account for a customer.
func handle_overview(c sdk.Context, in Input) (Output, error) {
    customer, err := CallCustomer(c, CustomerInput{ID: in.ID})
    return Output{Account: customer.Account}, err
}
```

For parallel calls use `RequestCustomer(input, &out)` with `c.Parallel`.
The generator merges the explicitly selected tools with handler declarations.
Declare every conditional dependency. Review `composite-rest tool describe overview`.

`dependency mock customer` prints one editable batch entry. Adapt placeholder
values to constraints, call order and expected output. For this example save
the following as `mock.json`.

```json
[{"name":"found","tool":"overview","input":{"id":"42"},"batches":[[{"name":"customer","args":{"id":"42"},"reply":{"account":"A"}}]],"want":{"account":"A"}}]
```

```sh
vmcp-tools composite-rest generate
vmcp-tools composite-rest test
vmcp-tools composite-rest build
vmcp-tools composite-rest mock --package plugin.vmcp
```

## Diagnose missing operations

With the development CLI, repeat the search with `--explain` to include excluded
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

Commit `vmcp.json` and the generated Go files alongside the handler. Each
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
Remove drops the local binding. Update any handler references yourself.

Older name-only bindings can be imported with sync. Add with `--tool` to record
an explicit association. Existing literal calls and `@depends` declarations
continue to work. Hand-authored projects without `vmcp.json` retain their
manual build path. Upload and map logical names in the gateway as before.

Objects generate fields for declared properties. Optional fields use pointers,
integers use int64 and numbers use float64. Arrays preserve nesting. Unions
and unconstrained values use json.RawMessage. Review numeric ranges, nulls
and open objects when writing handlers. Ambiguous Go identifiers fail generation.
The local checksum tracks SDK-visible schemas only. Gateway publication also
checks routing, security and provider configuration.


## Publish a plugin version

Run from a managed or hand-authored plugin directory with an authenticated
management context. The v3 upload endpoint requires platform administrator
access. Check the version in `vmcp.json` (managed) or `plugin.json` (manual).

```sh
vmcp-tools composite-rest publish --context dev
```

Enter an HTTPS source repository URL, visibility (`team` or `tenant`) and,
for team visibility, the team slug. The CLI builds and validates a fresh
`plugin.vmcp` with TinyGo by default. Use `--compiler go` for standard Go.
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
