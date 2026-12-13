<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Verification and packaging

[CLI reference](index.md) · [Usage guide](../guides/ci-cd.md)

```sh
vmcp-tools composite-rest verify --compiler go --require-tests -o json
```

- [vmcp-tools composite-rest build](#vmcp-tools-composite-rest-build)
- [vmcp-tools composite-rest check](#vmcp-tools-composite-rest-check)
- [vmcp-tools composite-rest validate](#vmcp-tools-composite-rest-validate)
- [vmcp-tools composite-rest verify](#vmcp-tools-composite-rest-verify)

## vmcp-tools composite-rest build

Compile and validate plugin.vmcp

```text
vmcp-tools composite-rest build [flags]
```

### Options

```text
      --compiler string   WASI compiler (tinygo or go) (default "tinygo")
      --emit-wasm         also write plugin.wasm
  -h, --help              help for build
      --raw               Preserve standard Go linker output
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest check

Check the manifest and stateless source rules

```text
vmcp-tools composite-rest check [flags]
```

### Options

```text
      --compiler string   WASI compiler (tinygo or go) (default "tinygo")
  -h, --help              help for check
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest validate

Verify a compiled plugin package

```text
vmcp-tools composite-rest validate [FILE] [flags]
```

### Options

```text
  -h, --help   help for validate
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest verify

Test and mock a freshly built managed plugin without updating dist

```text
vmcp-tools composite-rest verify [flags]
```

### Options

```text
      --compiler string   tinygo or go (default "tinygo")
  -h, --help              help for verify
  -o, --output string     json or yaml
      --require-tests     require a passing native test in each selected tool package
      --tool string       limit native tests and scenarios (build always includes all tools)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
