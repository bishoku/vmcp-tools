<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Upstream catalog

[CLI reference](index.md) · [Usage guide](../../cli/MANAGEMENT.md#inspect-authorized-resources)

```sh
vmcp-tools upstream list --type rest
```

- [vmcp-tools upstream](#vmcp-tools-upstream)
- [vmcp-tools upstream get](#vmcp-tools-upstream-get)
- [vmcp-tools upstream list](#vmcp-tools-upstream-list)
- [vmcp-tools upstream operation](#vmcp-tools-upstream-operation)
- [vmcp-tools upstream operations](#vmcp-tools-upstream-operations)
- [vmcp-tools upstream tools](#vmcp-tools-upstream-tools)

## vmcp-tools upstream

Read the authorized upstream catalog

```text
vmcp-tools upstream [flags] [command]
```

### Options

```text
  -h, --help            help for upstream
  -o, --output string   json or yaml, or compact (default for discovery)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools upstream get

Show upstream metadata and REST definitions

```text
vmcp-tools upstream get SLUG [flags]
```

### Options

```text
  -h, --help            help for get
      --max-bytes int   compact output byte budget (minimum 128) (default 16384)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools upstream list

List visible upstreams across all pages

```text
vmcp-tools upstream list [flags]
```

### Options

```text
  -h, --help            help for list
      --max-bytes int   compact output byte budget (minimum 128) (default 16384)
      --search string   match slug or name
      --team string     filter by owner
      --type string     filter by kind
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools upstream operation

Show published tool schemas and REST definition when available

```text
vmcp-tools upstream operation SLUG NAME [flags]
```

### Options

```text
      --depth int            object levels to expand (0–64) (default 3)
      --descriptions         include schema descriptions
      --find-field string    match field names at any depth
  -h, --help                 help for operation
      --input-only           show only input
      --max-bytes int        compact output byte budget (minimum 128) (default 16384)
      --output-only          show only output
      --output-path string   exact output path, e.g. issues[].fields
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools upstream operations

List configured REST operations

```text
vmcp-tools upstream operations SLUG [flags]
```

### Options

```text
  -h, --help            help for operations
      --max-bytes int   compact output byte budget (minimum 128) (default 16384)
      --search string   match operation, description or path
      --signatures      show tool input and output summaries
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools upstream tools

Show cached tool schemas for any provider

```text
vmcp-tools upstream tools SLUG [flags]
```

### Options

```text
  -h, --help            help for tools
      --max-bytes int   compact output byte budget (minimum 128) (default 16384)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```
