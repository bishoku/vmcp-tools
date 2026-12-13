# Create your first plugin

[Documentation](../README.md) · [Tool commands](../cli/tools.md) · [Fixture format](../reference/mock-fixtures.md)

This walkthrough builds a customer lookup tool from an empty managed project. The [quick start](../getting-started.md) scaffolds a working version instead.

Install the CLI with Go 1.27.5 or later. Put the Go binary directory on PATH.
The CLI defaults to TinyGo with wasm-opt. Pass `--compiler go` for standard Go.

```sh
vmcp-tools composite-rest initialize example.org/customers
cd customers
vmcp-tools composite-rest tool add lookup
```

Omit the module or tool name to be prompted. The final module segment names
the directory unless you supply a second argument. The WASI package stays
`main`. Development builds use the published SDK v1.0.0 by default.

## Declare the contract

Set the tool description and logical dependency in `vmcp.yaml`. This
example calls the SDK directly. For typed clients generated from live
operations see the [management guide](../../cli/MANAGEMENT.md#import-a-dependency).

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

## Implement the handler

Replace `internal/tools/lookup/handler.go` with the following code.

```go
package lookup

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
    ID string `json:"id" description:"Customer identifier."`
}
type Output struct {
    Name string `json:"name" description:"Display name"`
}

func Handle(c sdk.Context, in Input) (Output, error) {
    var out Output
    err := c.Call("customer", in, &out)
    return out, err
}
```

## Add a native test

Replace `internal/tools/lookup/handler_test.go` with this test. It checks the call the handler submits to the SDK.

```go
package lookup

import (
    "encoding/json"
    "testing"

    "github.com/bishoku/vmcp-tools/sdk"
)

func TestLookup(t *testing.T) {
    c := sdk.Context{Batch: func(req []sdk.Request) ([]json.RawMessage, error) {
        if len(req) != 1 || req[0].Name != "customer" || req[0].Args != (Input{ID: "A"}) {
            t.Fatalf("unexpected request: %+v", req)
        }
        return []json.RawMessage{json.RawMessage(`{"name":"Ada"}`)}, nil
    }}
    got, err := Handle(c, Input{ID: "A"})
    if err != nil || got.Name != "Ada" {
        t.Fatalf("got %+v, %v", got, err)
    }
}
```

## Exercise the compiled plugin

Replace `internal/tools/lookup/testdata/success.json` with a real scenario.

```json
{"name":"found","input":{"id":"A"},"batches":[[{"name":"customer","args":{"id":"A"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}
```

Run the following at the plugin root. Expect one passing test and one passing scenario. The lint warning about the unpinned customer alias is expected for a direct SDK call.

```sh
gofmt -w internal/tools/lookup/handler.go internal/tools/lookup/handler_test.go
vmcp-tools composite-rest generate --diff
vmcp-tools composite-rest generate
vmcp-tools composite-rest tool describe lookup
vmcp-tools composite-rest mock --lint
vmcp-tools composite-rest verify --compiler go --require-tests
vmcp-tools composite-rest build --compiler go
vmcp-tools composite-rest validate
vmcp-tools composite-rest mock --package dist/plugin.vmcp
```

## Scope and recovery

Project commands discover vmcp.yaml from subdirectories. Test and mock default
to the enclosing tool when invoked there. At the root they run all tools.
Use `--tool lookup` for a single package and `--scenario found` to filter mocks.
Tool removal archives the complete package under internal/tools/_removed_lookup.
Restore the package and YAML mapping together from version control.
