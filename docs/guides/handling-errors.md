# Handle missing data and upstream failures

[Documentation](../README.md) · [SDK examples](../../cli/internal/app/scaffold/.agents/skills/vmcp-sdk/SKILL.md)

Decide what a caller can trust when a dependency fails. For a repository overview, a genuine zero issues and an unavailable issue service mean different things.

| Case | Handler behavior | Test |
|---|---|---|
| Missing required input | Return a useful error before calling the host | Assert zero batches |
| Missing project mapping | Stop after repository lookup | Assert exactly one batch |
| Required service failure | Return an error and discard incomplete results | Inject a failing native Batch callback |
| Optional service failure | Agree on an explicit unavailable representation | Test both zero and absent values |
| Incomplete pagination | Bound requests and expose truncation or return an error | Exercise the last allowed page |

A parallel batch can leave partially populated destinations on failure. If two services require independent recovery, call them separately. Keep raw upstream bodies, credentials and user secrets out of errors and fixtures.

For the [lookup starter](../getting-started.md), add this test to `internal/tools/lookup/handler_test.go` and import `"errors"` in its existing import block.

```go
func TestCustomerUnavailable(t *testing.T) {
    unavailable := errors.New("customer unavailable")
    c := sdk.Context{Batch: func([]sdk.Request) ([]json.RawMessage, error) {
        return nil, unavailable
    }}
    _, err := Handle(c, Input{ID: "A"})
    if !errors.Is(err, unavailable) {
        t.Fatalf("expected customer failure, got %v", err)
    }
}
```

Run `vmcp-tools composite-rest test --tool lookup`. Native tests can inject host failures. Use [WASM fixtures](../reference/mock-fixtures.md) for successful exchanges and exact result comparisons.
