# Compact discovery and Go handler guidance

**Update automation before upgrading.** Commands that parse `upstream get`,
`upstream operation` or `upstream tools` must now request `-o json` or
`-o yaml` explicitly. Compact display is the default even through pipes.
Structured outputs retain their previous contracts.

Use `upstream operations SLUG --signatures` for discovery. For plugin work,
try `composite-rest dependency search --upstream bitbucket,sonar,jira --signatures`.
Inspect the projected SDK input and output with
`composite-rest dependency inspect UPSTREAM OPERATION` or read a local pin
with `composite-rest dependency inspect ALIAS`. Narrow large responses using
`--depth`, `--output-path`, `--find-field`, `--input-only` or `--output-only`.
See the [management guide](../MANAGEMENT.md) for limits and examples.

New projects include a Go SDK skill with a tested handler and native test.
For existing projects run `vmcp-tools composite-rest agents init --update --dry-run`,
then repeat without `--dry-run`. This adds missing files and refreshes unchanged
v1.3.0 instructions. Custom files are preserved for manual merging.

SDK v1.0.0, ABI c1 and pinned dependency hashes are unchanged.
