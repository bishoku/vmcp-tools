# Move a managed CLI v1 project to v2

CLI v2 uses a new Go module path. During review install from the repository
root with `go install ./cli/cmd/vmcp-tools`. After publication use
`go install github.com/bishoku/vmcp-tools/cli/v2/cmd/vmcp-tools@v2.0.0`.
Keep the original project available for comparison. Existing c1 packages
continue to use SDK v1.0.0. CLI v2 detects vmcp.json and requests manual migration.

1. Initialize a sibling project with the intended module path. Copy the plugin
   name and version to vmcp.yaml. Choose a fresh plugin version for upload.
2. Run `vmcp-tools composite-rest tool add NAME` for each tool. Move its code
   and native tests to internal/tools/PACKAGE. Export Handle. Input and Output
   are package-local names. Move shared models into an internal domain package.
3. Move public descriptions and all logical dependency names from annotations
   and bindings to tools.NAME.description and tools.NAME.dependencies. For a
   mapped dependency run dependency add with the original alias, upstream,
   operation and tool. Repeat --tool for shared bindings. Compare the live
   schema against your original pin before accepting drift.
4. For offline migration copy each bindings.ALIAS target into dependencies.ALIAS
   as upstream and operation. Create contracts/ALIAS.json containing upstream,
   operation and the original contract's input, output and hash at the top level.
   Preserve numeric precision. Run generate to verify checksums and produce clients.
5. Import MODULE/internal/gen/dependencies/PACKAGE. Replace CallCustomer with
   customer.Call, RequestCustomer with customer.Request and the old prefixed
   types with customer.Input and customer.Output.
6. Split mock.json by tool into testdata/*.json beside each handler. Replace
   starter fixtures. The tool follows the directory. Keep expected responses
   and ordered batches. Review customized agent instructions against the fresh
   guides using agents show. In a migrated project agents init --update --dry-run
   previews recognized template upgrades.
7. Run generate, test, check, build, validate and mock --package dist/plugin.vmcp.
   Compare tool names, descriptions, dependencies and schemas with the old
   manifest. Commit vmcp.yaml, contracts, generated Go, tests and guides.
   Point CI at dist/plugin.vmcp and run generate --check before building.
