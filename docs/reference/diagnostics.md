# Diagnostic codes

[Documentation](../README.md) · [Report shapes](../agents/structured-output.md) · [Troubleshooting](../troubleshooting.md)

Use `code` for branching and `message` for display. A diagnostic may include `tool`, `file`, `path` and `helpArgs`. Treat suggestions as data. Check the intended command and authorization before running it.

## Inventory and fixtures

Inspect the `diagnostics` array. Status can report several diagnostics while returning success.

| Code | Meaning | Next action |
|---|---|---|
| `INVENTORY_FAILED` | Could not collect project or selected tool information | Check the working directory, YAML, module and tool name |
| `TOOL_DEPENDENCY_REQUIRED` | Tool has no declared dependencies | Add a logical alias or use dependency add with the tool |
| `GENERATED_STALE` | Generated Go is missing, different or obsolete | Review generate --diff and regenerate intentionally |
| `ANALYSIS_FAILED` | Source or project analysis failed | Read the underlying error and repair imports, types or pins |
| `FIXTURE_READ_FAILED` | Scenario discovery, file reading or decoding failed | Check the selected tool, file path and JSON structure |
| `FIXTURE_MISSING` | No matching fixtures were discovered | Check the tool testdata directory or explicit fixture file |
| `SCENARIO_UNKNOWN` | Selected name does not match available scenarios | Run mock --list and use the exact label |
| `FIXTURE_INVALID` | Scenario failed static validation | Inspect the source index, input, want, aliases and pinned call schemas |

## Verification

The first failed stage sets `failure`. Later stages are skipped. Use stderr for details that are absent from the report.

| Code | What to check |
|---|---|
| `VERIFY_PREFLIGHT_FAILED` | Compiler selection, installed binaries, project loading and selected tool |
| `VERIFY_GENERATE_FAILED` | Generated Go freshness, manifest and handler schemas |
| `VERIFY_TEST_FAILED` | Native failures or missing passing tests under --require-tests |
| `VERIFY_BUILD_FAILED` | Stateless profile, linker, ABI or package validation |
| `VERIFY_MOCK_FAILED` | Missing scenarios, initialization, exchange mismatch, output or reset |

Errors from other commands may be plain text. Do not parse English error strings as stable identifiers.
