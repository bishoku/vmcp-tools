# Compose multiple REST APIs

[Documentation](../README.md) · [Discovery options](../cli/dependencies.md)

Suppose `overview` should return a repository name, a quality gate and an open issue count. First decide where the cross-service keys come from and whether the count covers all pages. The following operations are illustrative. Substitute authorized operations from your [management context](../../cli/MANAGEMENT.md#connect).

```sh
vmcp-tools composite-rest dependency search --upstream bitbucket,sonar,jira --signatures --team platform
vmcp-tools composite-rest dependency inspect bitbucket getRepository --team platform --depth 1
vmcp-tools composite-rest dependency inspect jira countOpen --team platform -o json
```

Check the projected output for both keys. Confirm that Jira provides a total. Counting the first page can silently underreport issues. Select operations interactively with `vmcp-tools composite-rest dependency add` or bind each explicitly in a managed project.

```sh
vmcp-tools composite-rest tool add overview
vmcp-tools composite-rest dependency add repository --upstream bitbucket --operation getRepository --tool overview --team platform
vmcp-tools composite-rest dependency add quality --upstream sonar --operation getGate --tool overview --team platform
vmcp-tools composite-rest dependency add issues --upstream jira --operation countOpen --tool overview --team platform
vmcp-tools composite-rest dependency inspect repository --output-path sonarKey
```

Set the tool description in vmcp.yaml. Inspect the generated clients before adapting the [tested handler, fixture and native test](../../cli/internal/app/scaffold/.agents/skills/vmcp-compose/references/repository-overview.md). Replace the example module path with the one in go.mod.

1. Call `repository.Call` once. Stop if either key is missing.
2. Submit `quality.Request` and `issues.Request` together using `c.Parallel`. Each needs a separate result destination.
3. Represent this as two fixture batches of lengths one and two. Keep the order within the parallel batch. Test a valid zero count and a missing mapping.
4. Run `vmcp-tools composite-rest generate`, then `vmcp-tools composite-rest verify --tool overview --compiler go --require-tests`. Verify all tools before publication.

See [failure handling](handling-errors.md) for optional sources and [contract drift](managing-contract-drift.md) for shared clients.
