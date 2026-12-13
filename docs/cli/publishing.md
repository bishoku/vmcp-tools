<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Publishing

[CLI reference](index.md) · [Usage guide](../../cli/MANAGEMENT.md#publish-a-plugin-version)

```sh
vmcp-tools composite-rest publish --help
```

- [vmcp-tools composite-rest publish](#vmcp-tools-composite-rest-publish)

## vmcp-tools composite-rest publish

Build a checked plugin and upload its version to the selected vMCP catalog

```text
vmcp-tools composite-rest publish [flags]
```

### Options

```text
      --compiler string        WASI compiler (tinygo or go) (default "tinygo")
      --expect-sha256 string   require a matching verified package digest before upload
  -h, --help                   help for publish
  -o, --output string          json or yaml
      --repository string      HTTPS source repository URL
      --scope string           team or tenant visibility
      --team string            owner team slug (implies team scope)
  -y, --yes                    upload without prompts using explicit metadata
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
