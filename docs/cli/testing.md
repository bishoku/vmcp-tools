<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Tests and WASM mocks

[CLI reference](index.md) · [Usage guide](../reference/mock-fixtures.md)

```sh
vmcp-tools composite-rest mock --lint -o json
```

- [vmcp-tools composite-rest mock](#vmcp-tools-composite-rest-mock)
- [vmcp-tools composite-rest test](#vmcp-tools-composite-rest-test)

## vmcp-tools composite-rest mock

Run fixture scenarios against source or a package

```text
vmcp-tools composite-rest mock [flags]
```

### Options

```text
      --compiler string   WASI compiler (tinygo or go) (default "tinygo")
      --fixtures string   explicit scenario file
  -h, --help              help for mock
      --lint              validate fixtures against local schemas without building
      --list              list matching scenarios without building
  -o, --output string     json or yaml for --list or --lint
      --package string    Use a compiled package without building
      --scenario string   select a scenario by name
      --tool string       select one tool
      --watch             rerun project scenarios on fixture and source changes
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest test

Refresh generated files and run native Go tests

```text
vmcp-tools composite-rest test [flags]
```

### Options

```text
  -h, --help          help for test
      --tool string   test one tool package
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
