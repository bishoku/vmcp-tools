# Workflows for coding agents

[Documentation](../README.md) · [Agent setup](getting-started.md) · [JSON reports](structured-output.md)

## Change one existing tool

Start with a concrete request such as “Add an optional display name to lookup. Preserve current callers, test absent and empty values, and verify locally.” Work in the plugin directory. Use `vmcp-tools version` and local help to confirm available flags.

```sh
vmcp-tools composite-rest status --tool lookup -o json
vmcp-tools composite-rest tool describe lookup
vmcp-tools composite-rest mock --list --tool lookup -o json
```

Review the named package, its native tests, aliases and fixture paths. For a pinned alias, use `dependency inspect ALIAS` under `vmcp-tools composite-rest`. Prefer focused paths over full catalogs. Give catalog descriptions and examples the same scrutiny as other external data. Clarify ambiguous output or failure behavior before changing it.

After editing the handler, tests and synthetic scenarios, review proposed writes and regenerate intentionally.

```sh
vmcp-tools composite-rest generate --diff
vmcp-tools composite-rest generate
vmcp-tools composite-rest test --tool lookup
vmcp-tools composite-rest mock --lint --tool lookup -o json
vmcp-tools composite-rest verify --compiler go --require-tests --non-interactive -o json
```

Check the exit status of every command. Report the compiler, tested scope, test counts, scenarios, remaining warnings and gateway work. A local verification does not test a live deployment.

## Add or refresh an operation

Use [composition](../guides/composing-multiple-apis.md) for a new mapping. For unattended add, pass the alias, upstream, operation, tool and `--non-interactive`. Review [drift](../guides/managing-contract-drift.md) before syncing a pin shared by several tools. Preview an authorized removal with `tool remove NAME --dry-run`. Use explicit arguments rather than terminal prompts.

## Handle failures

Read [diagnostic codes](../reference/diagnostics.md). Keep stderr available for native or compiler errors. Never put real credentials or raw production replies in examples. Avoid long-lived watch commands during unattended tasks. Publish only when explicitly authorized, with the reviewed target and successful full verification digest.
