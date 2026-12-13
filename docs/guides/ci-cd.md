# Verify in CI and publish a reviewed package

[Documentation](../README.md) · [Verify and build](../cli/verification.md) · [Publish](../cli/publishing.md)

## Iterate locally

Use `vmcp-tools composite-rest test --tool lookup` and `vmcp-tools composite-rest mock --lint --tool lookup` during development. Test refreshes generated files. Review `generate --diff` first if you need to see proposed writes. Use `mock --watch --compiler go` in a terminal for repeated scenarios. Fixture-only edits reuse the session's temporary package. Changes to local Go, module files, vmcp.yaml, contracts or compiler binaries trigger a rebuild. Restart for external dependencies, linked files or embedded assets. Use fresh verification for delivery.

## Check a managed project on GitHub Actions

Save this workflow in the plugin repository at `.github/workflows/verify.yml`. It assumes the plugin lives at the repository root, uses Go and has committed generated sources, fixtures, contracts and native tests. Use a trusted runner for project code. The verification job needs no management secrets.

```yaml
name: Verify plugin
on: [push, pull_request]
permissions:
  contents: read
jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          persist-credentials: false
      - uses: actions/setup-go@v7
        with:
          go-version: '1.27.5'
      - run: go install github.com/bishoku/vmcp-tools/cli/v2/cmd/vmcp-tools@v2.0.2
      - name: Verify tracked sources, tests and WASM
        run: |
          vmcp-tools composite-rest verify --compiler go --require-tests --non-interactive -o json > verification.json
      - uses: actions/upload-artifact@v7
        if: always()
        with:
          name: verification
          path: verification.json
```

Do not run generate or test before this check. They can repair stale files and hide drift. Verify checks generated Go, runs uncached native tests and builds one fresh validated temporary package. It runs all tools even when invoked from a tool directory. An explicit `--tool` narrows tests and mocks, while the build still includes every tool. Each selected tool needs a scenario. Without `--require-tests`, missing passing tests produce warnings.

Use a separate trusted job for [live contract checks](managing-contract-drift.md). For TinyGo install TinyGo and wasm-opt, then consistently select `--compiler tinygo`.

## Publish only in an authorized release job

Use the reviewed commit, matching compiler and the report from the successful full job. Configure the management context and scoped token in the release environment. The snippet uses jq to check the expected report before uploading. Replace the repository URL, context and team. Protect this job with your release approval process.

```sh
set -eu
digest=$(jq -er 'select(.schemaVersion == 1 and .compiler == "go" and (.stages | length) == 5 and all(.stages[]; .state == "passed")) | .sha256 | select(test("^[0-9a-f]{64}$"))' verification.json)
vmcp-tools composite-rest publish --compiler go --context dev \
  --repository https://github.com/example/customer-plugin --team crm \
  --non-interactive --yes --expect-sha256 "$digest" -o json
```

A digest alone does not prove a full test run. Publish rebuilds and stops before upload on a mismatch. After success, retain the receipt and [configure gateway bindings](../../cli/MANAGEMENT.md#publish-a-plugin-version).
