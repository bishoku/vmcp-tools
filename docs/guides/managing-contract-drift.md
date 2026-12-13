# Review contract drift before updating clients

[Documentation](../README.md) · [Dependency commands](../cli/dependencies.md)

Use one management context and owner scope throughout. In this example, `customer` is an existing pinned alias shared by one or more tools. Start with a clean diff so you can review the update separately.

```sh
vmcp-tools composite-rest dependency inspect customer
vmcp-tools composite-rest dependency diff customer --context dev --team crm -o json
vmcp-tools composite-rest dependency sync customer --context dev --team crm --dry-run -o json
```

The diff is keyed by alias. Read `status`, `changes`, `risks`, `tools` and `remoteHash`. Inspect removed fields, required inputs, optional outputs, types and limits. A review-only change may still affect behavior. The preview includes the planned files, while `diff --check` returns nonzero on drift or lookup errors.

After approval, set `REVIEWED_HASH` to the complete reviewed value, including `sha256:`. The guard accepts one alias at a time.

```sh
vmcp-tools composite-rest dependency sync customer --context dev --team crm --expect-hash "${REVIEWED_HASH:?set the reviewed remoteHash}"
git diff -- vmcp.yaml contracts internal/gen cmd/plugin
```

If the hash changed, repeat the review. Update every affected handler and fixture. Check new files with `git status`, regenerate as needed and run [full verification](ci-cd.md). Commit the snapshots and generated clients alongside the source. Without an alias, sync targets all pins.

The checksum describes the visible schemas. Gateway routing and policy may change independently. See the [management guide](../../cli/MANAGEMENT.md#review-and-refresh) for removing unused aliases.
