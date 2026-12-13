# Run a plugin locally

[Documentation](README.md) · [Installation](installation.md) · [CLI reference](cli/index.md)

Use Go 1.27.5 or later and CLI v2.0.1 or later. Run these commands outside an existing Go workspace in a directory without a `quick` subdirectory. The first run may download Go modules. The example uses synthetic data and needs no vMCP account.

```sh
vmcp-tools version
vmcp-tools composite-rest initialize example.org/quick --example lookup
cd quick
vmcp-tools composite-rest doctor --compiler go
vmcp-tools composite-rest status --tool lookup -o json
vmcp-tools composite-rest mock --list
vmcp-tools composite-rest mock --lint
vmcp-tools composite-rest verify --compiler go --require-tests
```

Expect five passing stages, one native test, one scenario and a SHA-256 digest. The lint warning about an unpinned `customer` is expected. This example declares a logical dependency without importing a REST contract.

## See a failure

Open `internal/tools/lookup/testdata/success.json`. Change only `want.name` from `Ada` to `Eve`. Run `vmcp-tools composite-rest mock --compiler go`. The failure names the fixture and the differing path `/name`. Restore `Ada` and rerun verify. Lint alone cannot detect that two valid strings differ.

## Keep the package

```sh
vmcp-tools composite-rest build --compiler go
vmcp-tools composite-rest validate
vmcp-tools composite-rest mock --package dist/plugin.vmcp
```

Verify builds in a temporary directory. Build writes `dist/plugin.vmcp`. The last command uses those exact bytes even if you subsequently edit the handler. Next, [create your own tool](guides/your-first-plugin.md) or [connect a catalog](../cli/MANAGEMENT.md#connect).
