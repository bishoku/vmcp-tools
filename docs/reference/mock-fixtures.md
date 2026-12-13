# Mock fixtures

[Documentation](../README.md) · [Mock command](../cli/testing.md)

Put one scenario or an array in `internal/tools/PACKAGE/testdata/*.json`. The directory selects the tool. For an external file use `--fixtures PATH` with a `tool` on each case or supply `--tool NAME`. Paths are relative to the calling directory.

```json
{
  "name": "found",
  "input": {"id": "A"},
  "batches": [[{"name": "customer", "args": {"id": "A"}, "reply": {"name": "Ada"}}]],
  "want": {"name": "Ada"}
}
```

| Field | Meaning |
|---|---|
| `name` | Nonempty scenario label. Filters match the exact value |
| `input` | JSON argument matching the tool input schema |
| `batches` | Ordered groups of SDK calls. Use an empty array for no calls |
| `name`, `args`, `reply` within a batch | Declared alias, expected arguments and projected SDK response |
| `want` | Handler result before the gateway adds the outer result wrapper |

For a pinned alias, use `vmcp-tools composite-rest dependency mock ALIAS` to draft one batch entry. Replace placeholders with synthetic values. See [a sequential call followed by parallel calls](../../cli/internal/app/scaffold/.agents/skills/vmcp-compose/references/repository-overview.md).

```sh
vmcp-tools composite-rest mock --list -o json
vmcp-tools composite-rest mock --lint --tool lookup -o json
vmcp-tools composite-rest mock --tool lookup --scenario found --compiler go
```

A failure at `success.json[0]` points to the first scenario. Batch and call numbers start at one. A mismatch at `/name` identifies the first differing JSON field. For `mock --watch`, keep fixtures under the tool directory. Stop with Ctrl+C. See [iteration and CI](../guides/ci-cd.md).

## Test compiled plugins locally

`vmcp-tools composite-rest test` runs native Go tests. Run `vmcp-tools composite-rest mock` during development
to compile the current sources with TinyGo and execute the real WASI reactor.
The temporary build leaves any existing plugin.vmcp untouched. Compiler errors,
traps and mismatches fail the command. Use synthetic data because mismatch
diagnostics can print arguments and results.

```sh
vmcp-tools composite-rest mock --tool lookup
vmcp-tools composite-rest mock --compiler go
vmcp-tools composite-rest mock --package dist/plugin.vmcp
```

The last command tests the specified package without a compiler. It may predate your source edits. The low-level fixture
[mock.json](../../cli/internal/app/testdata/reactor/mock.json) exercises both branches. Each
scenario has a name, input, ordered batches and expected final JSON in want.
Each batch lists the logical name, args and projected reply of each call in
submission order. Missing, extra or undeclared calls fail. Object key order
is ignored. Numeric tokens must match exactly, including large IDs.

The runner compiles once, probes reset on a disposable instance and reuses
one instance across cases. It shares the gateway exchange implementation and allows no live service calls.
Local limits are 5 seconds per case, 64 MiB linear memory, 64 calls, 256 KiB
per message and 16 MiB total exchange traffic. Fixtures exercise plugin logic.
Gateway authorization, HTTP mapping, scheduling, deployment limits and pooled
state need separate integration tests.
