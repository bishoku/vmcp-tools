# Read CLI output in automation

[Documentation](../README.md) · [Diagnostics](../reference/diagnostics.md) · [CI example](../guides/ci-cd.md)

Select `-o json` explicitly on supported commands. Redirect stdout to a file and retain stderr for progress, compiler output, warnings and failures. Default text can be compact, tabular or human-oriented. Schema display filters such as `--depth` and `--find-field` cannot be combined with full JSON or YAML output.

## Report shapes

| Command under `vmcp-tools composite-rest` | Fields to inspect |
|---|---|
| `status` | `schemaVersion`, `name`, `version`, `sdk`, `abi`, `generatedGo`, `package`, `tools`, optional `bindings` and `diagnostics` |
| `tool list` | Inventory with tool name, directory, dependencies and fixture paths. Project analysis fields can be absent |
| `doctor` | `schemaVersion`, `compiler`, `paths`, `versions`, `ok`, optional `project` and `error` |
| `mock --list`, `mock --lint` | `schemaVersion`, `scenarios` with tool, name and source, plus `diagnostics` |
| `verify` | `schemaVersion`, `compiler`, `compilerVersion`, `pluginVersion`, `tools`, `tests`, `skippedTests`, `passedScenarios`, `stages`, `warnings`, optional `sha256` and `failure` |
| `dependency diff` | Map keyed by alias. Each value has `status`, `changes`, `risks`, `remoteHash` and `tools` |
| `dependency sync --dry-run` | `dependencies` report and `files` with `action` and `path` |

The inventory, doctor, scenario and verification reports currently use `schemaVersion: 1`. This version is independent of vmcp.yaml schema 2. Allow additive fields. Earlier commands such as dependency diff retain their own shapes. The output flag on a command group does not guarantee a JSON payload for every write operation.

## Examples

A successful `mock --list -o json` for the lookup starter produces

```json
{
  "schemaVersion": 1,
  "scenarios": [
    {"tool":"lookup","name":"found","source":"internal/tools/lookup/testdata/success.json[0]"}
  ],
  "diagnostics": []
}
```

An excerpt from a failed verification might look like this. The skipped stages are still present in the full report.

```json
{
  "schemaVersion": 1,
  "failure": {"code":"VERIFY_TEST_FAILED","message":"no passing native tests for lookup"},
  "stages": [
    {"name":"test","state":"failed","durationMs":281},
    {"name":"build","state":"skipped","durationMs":0},
    {"name":"mock","state":"skipped","durationMs":0}
  ]
}
```

## Decide whether to proceed

1. Capture the process status. CLI errors return 1, success returns 0. Early argument, project lookup or locking errors can leave stdout empty. Preserve stderr and reject invalid JSON.
2. Interpret the report by command. Status is informational and can succeed with diagnostics. `generatedGo` may be `current`, `stale` or `unknown`. Package presence is independent of source freshness.
3. Verify runs `preflight`, `generate`, `test`, `build` and `mock` in order. Require a successful exit and all five stages `passed`. Check the selected tools, compiler and warnings. Tests count completed top-level tests including failures, excluding skipped tests and subtests.
4. A mock failure can leave a SHA-256 in the report. Use only a successful full run when guarding publication. See the [release job](../guides/ci-cd.md#publish-only-in-an-authorized-release-job).
