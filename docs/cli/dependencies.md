<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# REST dependencies

[CLI reference](index.md) · [Usage guide](../guides/managing-contract-drift.md)

```sh
vmcp-tools composite-rest dependency list
```

- [vmcp-tools composite-rest dependency](#vmcp-tools-composite-rest-dependency)
- [vmcp-tools composite-rest dependency add](#vmcp-tools-composite-rest-dependency-add)
- [vmcp-tools composite-rest dependency diff](#vmcp-tools-composite-rest-dependency-diff)
- [vmcp-tools composite-rest dependency inspect](#vmcp-tools-composite-rest-dependency-inspect)
- [vmcp-tools composite-rest dependency list](#vmcp-tools-composite-rest-dependency-list)
- [vmcp-tools composite-rest dependency mock](#vmcp-tools-composite-rest-dependency-mock)
- [vmcp-tools composite-rest dependency remove](#vmcp-tools-composite-rest-dependency-remove)
- [vmcp-tools composite-rest dependency search](#vmcp-tools-composite-rest-dependency-search)
- [vmcp-tools composite-rest dependency sync](#vmcp-tools-composite-rest-dependency-sync)

## vmcp-tools composite-rest dependency

Discover REST operations and manage offline contracts

```text
vmcp-tools composite-rest dependency [flags] [command]
```

### Options

```text
  -h, --help            help for dependency
  -o, --output string   json or yaml, or compact (default for discovery)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest dependency add

Pin an operation and declare it for one or more tools

```text
vmcp-tools composite-rest dependency add [NAME] [flags]
```

### Options

```text
  -h, --help               help for add
      --operation string   original operation name
      --team string        check gateway targets for this owner team
      --tenant             check gateway targets for tenant ownership
      --tool strings       local tool name (repeatable)
      --upstream string    REST upstream slug
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency diff

Report schema drift without writing files

```text
vmcp-tools composite-rest dependency diff [NAME] [flags]
```

### Options

```text
      --check         fail on drift
  -h, --help          help for diff
      --team string   check gateway targets for this owner team
      --tenant        check gateway targets for tenant ownership
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency inspect

Inspect a pinned dependency offline or a live projected SDK contract

```text
vmcp-tools composite-rest dependency inspect ALIAS | UPSTREAM OPERATION [flags]
```

### Options

```text
      --depth int            object levels to expand (0–64) (default 3)
      --descriptions         include schema descriptions
      --find-field string    match field names at any depth
  -h, --help                 help for inspect
      --input-only           show only input
      --max-bytes int        compact output byte budget (minimum 128) (default 16384)
      --output-only          show only output
      --output-path string   exact output path, e.g. issues[].fields
      --team string          check gateway targets for this owner team
      --tenant               check gateway targets for tenant ownership
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency list

Show local bindings

```text
vmcp-tools composite-rest dependency list [flags]
```

### Options

```text
  -h, --help   help for list
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency mock

Print an editable mock batch entry

```text
vmcp-tools composite-rest dependency mock NAME [flags]
```

### Options

```text
  -h, --help   help for mock
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency remove

Remove a local binding and its generated helpers

```text
vmcp-tools composite-rest dependency remove NAME [flags]
```

### Options

```text
  -h, --help   help for remove
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency search

Find visible GET candidates (use --team or --tenant for gateway eligibility)

```text
vmcp-tools composite-rest dependency search [QUERY] [flags]
```

### Options

```text
      --explain            show visible REST operations and explain exclusions (use --team or --tenant for gateway eligibility)
  -h, --help               help for search
      --max-bytes int      compact output byte budget (minimum 128) (default 16384)
      --signatures         show projected SDK signatures
      --team string        check gateway targets for this owner team
      --tenant             check gateway targets for tenant ownership
      --upstream strings   restrict to comma-separated upstream slugs
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```

## vmcp-tools composite-rest dependency sync

Replace selected pins with current catalog schemas

```text
vmcp-tools composite-rest dependency sync [NAME] [flags]
```

### Options

```text
      --dry-run              preview file changes without updating pins
      --expect-hash string   require the reviewed remoteHash for one alias
  -h, --help                 help for sync
      --team string          check gateway targets for this owner team
      --tenant               check gateway targets for tenant ownership
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml, or compact (default for discovery)
```
