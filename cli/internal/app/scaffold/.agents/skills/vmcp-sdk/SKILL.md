---
name: vmcp-sdk
description: Implement and test Go Composite REST tool handlers using the vMCP SDK, generated dependency helpers, sequential calls and parallel batches. Use when editing handler code or diagnosing SDK integration.
---

# Write a Go tool with the vMCP SDK

This is the project API reference for SDK v1.0.0 and ABI c1. Start here and
inspect the generated helper declarations for project-specific names. You
normally need no SDK checkout or module cache search. Check the project's
go.mod if its SDK differs. Keep the pin unless an upgrade was requested.

## From a requested output to a handler

Work at the plugin root. For discovery and unresolved business rules use
[compose](../vmcp-compose/SKILL.md). For an existing tool reuse its handler.
Inspect the package path and fixtures with `vmcp-tools composite-rest status --tool NAME -o json`.
For a new customer summary, substitute real names in these example commands.

```sh
vmcp-tools composite-rest dependency inspect crm lookup --depth 2
vmcp-tools composite-rest tool add summary --non-interactive
vmcp-tools composite-rest dependency add customer --upstream crm --operation lookup --tool summary --non-interactive
vmcp-tools composite-rest dependency inspect customer
```

The first inspect checks a live candidate. Add the intended owner flag to
live inspect and add when known. The last reads the local pin, including
the projected result the SDK actually decodes. Use --find-field or
--output-path for nested data. Preserve a real inner field named result.

Edit internal/tools/summary/handler.go. Set the public description in vmcp.yaml. Substitute your module path for example.org/guide. Inspect the generated customer package for exact field names.
For a required string id and name the complete handler can look like this.

```go
package summary

import (
	"errors"
	"example.org/guide/internal/gen/dependencies/customer"

	"github.com/bishoku/vmcp-tools/sdk"
)

type Input struct {
	ID string `json:"id" description:"Customer identifier"`
}
type Output struct {
	Name string `json:"name"`
}

// Handle returns the name of the requested customer.
func Handle(c sdk.Context, in Input) (Output, error) {
	if in.ID == "" {
		return Output{}, errors.New("customer id is required")
	}
	reply, err := customer.Call(c, customer.Input{ID: in.ID})
	if err != nil {
		return Output{}, err
	}
	return Output{Name: reply.Name}, nil
}
```

Public structs use exported fields, explicit JSON tags, supported local
structs, scalars and slices. Use omitempty or omitzero only for optional
fields. Preserve required false, zero and empty arrays. Check pointers before
dereferencing. Inspect generated types for raw JSON fallbacks. Decode them
into checked local values before using them. Avoid leaking raw replies in errors.

## Calls and lifetime

- customer.Call(c, args) returns the typed projected reply and an error.
  Its logical alias is customer. Each alias must be declared for every
  handler that might use it, including conditional paths.
- c.Call("customer", args, &reply) uses the same host for a manual call.
  Pass an object matching the pinned input and a non-nil destination pointer.
  Declare indirect names in tools.summary.dependencies in vmcp.yaml.
- For dependent calls, validate the first result before constructing the next
  input. Skip optional calls explicitly. Bound page counts and fan-out.
- For independent calls use c.Parallel(quality.Request(q, &gate),
  issues.Request(i, &counts)). The manual equivalent uses sdk.Request{Name:
  "quality", Args: q, Into: &quality}. Each destination must be distinct.
  Replies decode in submission order. On error some destinations may already
  be populated. Discard that batch or make separate calls for partial results.
  See the [tested three-provider handler](../vmcp-compose/references/repository-overview.md).
- The host owns credentials, HTTP, quotas and deadlines. Never issue direct
  network requests. Keep all request state local. A reused WASM instance
  can retain globals. Never retain Context, Batch, arguments or responses.
  Avoid goroutines, init hooks and mutable globals. The CLI generates the
  WASM dispatcher and reset exports. Leave generated files untouched.

## Test the handler without a live service

Save in internal/tools/summary/handler_test.go. Batch injection is for native tests.
Assert aliases and arguments, then return one raw projected JSON value per
request. Also cover host errors and skipped branches when relevant.

```go
package summary

import (
	"encoding/json"
	"testing"

	"github.com/bishoku/vmcp-tools/sdk"
)

func TestSummary(t *testing.T) {
	c := sdk.Context{Batch: func(req []sdk.Request) ([]json.RawMessage, error) {
		if len(req) != 1 || req[0].Name != "customer" {
			t.Fatalf("unexpected batch %v", req)
		}
		args, err := json.Marshal(req[0].Args)
		if err != nil || string(args) != `{"id":"42"}` {
			t.Fatalf("arguments %s: %v", args, err)
		}
		return []json.RawMessage{json.RawMessage(`{"name":"Ada"}`)}, nil
	}}
	got, err := Handle(c, Input{ID: "42"})
	if err != nil || got.Name != "Ada" {
		t.Fatalf("%+v %v", got, err)
	}
}
```

Format edited Go files and run go mod tidy when imports change. Review the
proposed file list before generating. After replacing the starter fixture, run

```sh
vmcp-tools composite-rest generate --diff
vmcp-tools composite-rest generate
vmcp-tools composite-rest tool describe summary
vmcp-tools composite-rest test --tool summary
vmcp-tools composite-rest mock --lint --tool summary -o json
```

Inspect public fields and aliases. A successful native command can run zero
tests. Follow [verify](../vmcp-verify/SKILL.md) for full verification and WASM scenarios.
Publish only with explicit authorization.


## Focused examples

Read only the relevant example for [sequential calls](references/sequential.md),
[parallel calls](references/parallel.md), [conditional calls](references/conditional.md)
or [failure handling](references/error-handling.md). Each uses the repository
overview aliases. Replace module paths and fields with the local contract.
