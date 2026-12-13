# WASM mocks

List scenario names with `vmcp-tools composite-rest mock --list --tool overview -o json`.
Use the exact name from the [tested fixture](../../vmcp-compose/references/repository-overview.md).

```sh
vmcp-tools composite-rest mock --lint --tool overview
vmcp-tools composite-rest mock --tool overview --scenario 'mapped projects with no open issues'
```

Each testdata JSON file holds a scenario or an array. Put sequential calls
in separate batches and parallel replies in submission order. Read file indices
as zero-based. Lint cannot validate unpinned upstream replies. Use
`--package dist/plugin.vmcp` for a specific build. This can be older than
the source. Run full verify before delivery.
