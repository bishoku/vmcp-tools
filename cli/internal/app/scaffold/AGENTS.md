# vMCP project instructions

Read [AGENT.md](AGENT.md) first.

Work from the plugin root. Start with `vmcp-tools version` and
`vmcp-tools composite-rest status -o json`. Use `--non-interactive` in scripts.
Open the relevant files under `.agents/skills/` directly when needed.
Use vmcp-compose for discovery, vmcp-sdk before editing Go and vmcp-verify
before delivery. Run full verification even after a focused check.
Publish only on explicit request.
