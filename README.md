# vmcp-tools

Go SDK and CLI for [vMCP](https://github.com/bishoku/vmcp) Composite REST plugins.
Build several tools into one WASM package, test it with mock REST responses and
upload the checked package through the admin console or the CLI.

Install CLI v2 with Go 1.27.5 or later using
`go install github.com/bishoku/vmcp-tools/cli/v2/cmd/vmcp-tools@v2.0.2`.
To build from this checkout, run `go install ./cli/cmd/vmcp-tools`. For existing projects follow the
[manual migration guide](cli/MIGRATION.md). The SDK uses root tags such as
`v1.0.0`. CLI v2 uses module suffix `/cli/v2` and tags such as `cli/v2.0.2`.
See [release procedures](RELEASING.md).

## Try a plugin locally

This example uses synthetic customer data. It needs no management token.

```sh
vmcp-tools composite-rest initialize example.org/quick --example lookup
cd quick
vmcp-tools composite-rest verify --compiler go --require-tests
```

Expect one native test and one WASM scenario to pass. Verify builds a temporary package. To keep it, run `vmcp-tools composite-rest build --compiler go`.

## Documentation

Start with the [documentation index](docs/README.md) or look up a command in the [generated CLI reference](docs/cli/index.md).

| Task | Guide |
|---|---|
| Set up a compiler | [Install](docs/installation.md) · [First run](docs/getting-started.md) |
| Implement a tool | [Your first plugin](docs/guides/your-first-plugin.md) · [vmcp.yaml](docs/reference/vmcp-yaml.md) · [Go SDK](cli/internal/app/scaffold/.agents/skills/vmcp-sdk/SKILL.md) |
| Discover and compose REST operations | [Management guide](cli/MANAGEMENT.md) · [Multiple APIs](docs/guides/composing-multiple-apis.md) |
| Test and deliver | [Fixtures](docs/reference/mock-fixtures.md) · [CI/CD](docs/guides/ci-cd.md) · [Publish](cli/MANAGEMENT.md#publish-a-plugin-version) |
| Use coding agents | [Setup](docs/agents/getting-started.md) · [Agent workflows](docs/agents/workflows.md) · [Structured output](docs/agents/structured-output.md) |
| Diagnose an issue | [Troubleshooting](docs/troubleshooting.md) · [Diagnostic codes](docs/reference/diagnostics.md) |
| Understand the runtime | [Compatibility, stateless checks and compiler behavior](docs/reference/compatibility.md) |

See the [release notes](cli/release-notes/v2.0.2.md) and [Apache 2.0 license](LICENSE).

## Prebuilt CLI archives

Choose `darwin` for macOS or `linux` and
`arm64` or `amd64` for the CPU. Download the archive, `SHA256SUMS` and
`SHA256SUMS.sigstore.json` from the same release into an empty directory.
Wait for all three files. The signed manifest covers every archive.

Verify the Apple Silicon download with Cosign 3. For a manual backfill from main, use refs/heads/main only after confirming the publishing run.

```sh
set -eu
tag=v2.0.2
ref=refs/tags/cli/$tag
archive="vmcp-tools_${tag}_darwin_arm64.tar.gz"
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity "https://github.com/bishoku/vmcp-tools/.github/workflows/release.yml@$ref" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
awk -v file="$archive" '$2 == file {print; found=1} END {exit !found}' SHA256SUMS > selected.sha256
shasum -a 256 -c selected.sha256
tar -xzf "$archive"
./vmcp-tools version
```

Put the verified executable on PATH. The archive also contains the source
revision and license. The signature authenticates the release manifest.
It does not provide Apple notarization or sign plugins. Building plugins
still needs the compiler toolchain. Go installation remains available
independently of archive publication.
