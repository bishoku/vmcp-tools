<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Plugin tools

[CLI reference](index.md) · [Usage guide](../reference/vmcp-yaml.md)

```sh
vmcp-tools composite-rest tool list -o json
```

- [vmcp-tools composite-rest tool](#vmcp-tools-composite-rest-tool)
- [vmcp-tools composite-rest tool add](#vmcp-tools-composite-rest-tool-add)
- [vmcp-tools composite-rest tool describe](#vmcp-tools-composite-rest-tool-describe)
- [vmcp-tools composite-rest tool list](#vmcp-tools-composite-rest-tool-list)
- [vmcp-tools composite-rest tool remove](#vmcp-tools-composite-rest-tool-remove)

## vmcp-tools composite-rest tool

Manage tools in this plugin

```text
vmcp-tools composite-rest tool [flags] [command]
```

### Options

```text
  -h, --help   help for tool
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest tool add

Create a typed handler stub

```text
vmcp-tools composite-rest tool add [name] [flags]
```

### Options

```text
  -h, --help   help for add
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest tool describe

Inspect public schemas and declared dependencies

```text
vmcp-tools composite-rest tool describe NAME [flags]
```

### Options

```text
      --depth int            object levels to expand (0–64) (default 3)
      --descriptions         include schema descriptions
      --find-field string    match field names at any depth
  -h, --help                 help for describe
      --input-only           show only input
      --max-bytes int        compact output byte budget (minimum 128) (default 16384)
  -o, --output string        json or yaml
      --output-only          show only output
      --output-path string   exact output path, e.g. issues[].fields
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest tool list

List tools, packages and dependencies

```text
vmcp-tools composite-rest tool list [flags]
```

### Options

```text
  -h, --help            help for list
  -o, --output string   json or yaml
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest tool remove

Archive the handler and remove its export

```text
vmcp-tools composite-rest tool remove [name] [flags]
```

### Options

```text
      --dry-run   preview the archive and generated file changes
  -h, --help      help for remove
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
