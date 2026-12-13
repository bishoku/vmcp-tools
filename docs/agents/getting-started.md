# Set up a coding agent

[Documentation](../README.md) · [Agent workflows](workflows.md) · [Output formats](structured-output.md)

## Coding agents in plugin projects

`composite-rest initialize` includes repository-local instructions.
Open the plugin directory as the agent
workspace and commit the guides alongside the project.

For a project that already has `vmcp.yaml`, run these commands from its root.

```sh
vmcp-tools composite-rest agents init --dry-run
vmcp-tools composite-rest agents init
vmcp-tools composite-rest agents init --update --dry-run
vmcp-tools composite-rest agents init --update
vmcp-tools composite-rest agents show AGENT.md
```

Plain init adds missing files. Use `--update` to refresh recognized, unmodified templates from previous releases. The available templates depend on the installed CLI. Install CLI v2.0.2 or later for the updated workflows and examples. Both modes preserve custom instructions. When a file differs,
use `agents show PATH` to review the bundled instructions and merge relevant
parts yourself. Keep links from existing agent entry files to `AGENT.md`.

[AGENT.md](../../cli/internal/app/scaffold/AGENT.md) is the shared starting point.
Codex and Antigravity can follow `AGENTS.md`, Claude Code imports the guide
from `CLAUDE.md`, and GitHub Copilot gets a repository instruction under
`.github/`. The compose, [Go SDK](../../cli/internal/app/scaffold/.agents/skills/vmcp-sdk/SKILL.md) and verification skills live in `.agents/skills/`. Agents can read the linked
files directly even when automatic skill loading is unavailable.

| Task | Project skill |
|---|---|
| Discover operations and review mappings | [vmcp-compose](../../cli/internal/app/scaffold/.agents/skills/vmcp-compose/SKILL.md) |
| Implement handlers and native tests | [vmcp-sdk](../../cli/internal/app/scaffold/.agents/skills/vmcp-sdk/SKILL.md) |
| Verify changes and prepare an authorized upload | [vmcp-verify](../../cli/internal/app/scaffold/.agents/skills/vmcp-verify/SKILL.md) |

Try a request like this after configuring a management context.

> Build a repository overview tool using Bitbucket, Sonar and Jira. Accept a
> repository slug and return repository, qualityGate and openIssues. Inspect
> the available operations first. Ask me about unresolved project mappings
> or failure behavior. Implement and test the tool locally.

The [worked example](../../cli/internal/app/scaffold/.agents/skills/vmcp-compose/references/repository-overview.md)
uses synthetic operations. The CLI tests compile its handler and exercise its
mock against a WASM package. Actual projects use their own catalog contracts.

### Inspect contracts with less context

Upstream details now default to compact text, including when piped. **Update
scripts that parse the previous default to pass `-o json`**. Explicit JSON and
YAML retain their existing shapes.

```sh
vmcp-tools composite-rest dependency search --upstream bitbucket,sonar,jira --signatures
vmcp-tools composite-rest dependency inspect bitbucket getRepository --depth 1
vmcp-tools composite-rest dependency inspect repository --output-path owner
```

The last command uses a pinned local alias offline. See [catalog discovery](../../cli/MANAGEMENT.md#inspect-authorized-resources)
for field selection, limits and measured token counts.
