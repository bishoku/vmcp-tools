# Independent releases

Use go.work for local development. Test both modules separately with GOWORK=off
before merging. Verify the tagged source is on main with successful push CI.
Obtain release approval and never move tags.

## SDK

Prepare release-notes/vX.Y.Z.md before merging. After pushing the approved tag, dispatch sdk-release.yml from main to publish the GitHub notes.

Publish a root vX.Y.Z tag and matching notes for SDK changes. The Go module
is distributed directly by tag. CLI packaging ignores SDK releases. Keep
the sdk import path stable. Test old plugins and coordinate contract changes
with gateway maintainers.

## CLI

Update cli/release-notes and rehearse scripts/test-install.sh with the bare
version (for example v2.0.0). The module path ends in cli/v2. Publish a GitHub release tagged cli/v2.Y.Z from verified main.
The release workflow builds the public CLI submodule, signs SHA256SUMS and
checks downloaded assets. For recovery dispatch release.yml on main using
the full tag. Retry failed jobs to reuse artifacts. Never overwrite conflicts.
Verify the exact signing ref using the README. Check a clean versioned install,
generated SDK pin and mock execution. Update gateway compatibility pins
separately when adopting the new CLI.
