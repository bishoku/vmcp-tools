# Native tests

Run `vmcp-tools composite-rest test --tool overview` from the project root.
The CLI refreshes generated files first. Use `go test ./internal/tools/overview`
for existing sources without regeneration. Inject sdk.Context.Batch to check
aliases, arguments, skipped branches and host failures. See the
[compiled example](../../vmcp-sdk/SKILL.md).

Check for empty suites and skipped tests. Finish with
`vmcp-tools composite-rest verify --require-tests -o json` from any project
directory without a tool filter. Each tool package needs a passing native test.
