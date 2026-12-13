<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Projects and agent instructions

[CLI reference](index.md) · [Usage guide](../guides/your-first-plugin.md)

```sh
vmcp-tools composite-rest status -o json
```

- [vmcp-tools composite-rest](#vmcp-tools-composite-rest)
- [vmcp-tools composite-rest agents](#vmcp-tools-composite-rest-agents)
- [vmcp-tools composite-rest agents init](#vmcp-tools-composite-rest-agents-init)
- [vmcp-tools composite-rest agents show](#vmcp-tools-composite-rest-agents-show)
- [vmcp-tools composite-rest doctor](#vmcp-tools-composite-rest-doctor)
- [vmcp-tools composite-rest generate](#vmcp-tools-composite-rest-generate)
- [vmcp-tools composite-rest initialize](#vmcp-tools-composite-rest-initialize)
- [vmcp-tools composite-rest status](#vmcp-tools-composite-rest-status)

## vmcp-tools composite-rest

Develop a Composite REST plugin

```text
vmcp-tools composite-rest [flags] [command]
```

### Options

```text
  -h, --help   help for composite-rest
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest agents

Manage repository-local instructions for coding agents

```text
vmcp-tools composite-rest agents [flags] [command]
```

### Options

```text
  -h, --help   help for agents
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest agents init

Add missing agent guides to an existing vmcp.yaml project

```text
vmcp-tools composite-rest agents init [flags]
```

### Options

```text
      --dry-run   preview files without writing them
  -h, --help      help for init
      --update    also refresh recognized unmodified bundled guides
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest agents show

Print a bundled guide for comparison or manual merging

```text
vmcp-tools composite-rest agents show PATH [flags]
```

### Options

```text
  -h, --help   help for show
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest doctor

Check local compiler paths and project SDK

```text
vmcp-tools composite-rest doctor [flags]
```

### Options

```text
      --compiler string   tinygo or go (default "tinygo")
  -h, --help              help for doctor
  -o, --output string     json or yaml
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest generate

Refresh Go sources and manifest

```text
vmcp-tools composite-rest generate [flags]
```

### Options

```text
      --check   verify tracked Go sources without writing
      --diff    preview file additions, updates and deletions
  -h, --help    help for generate
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest initialize

Create a Go plugin project

```text
vmcp-tools composite-rest initialize [module [directory]] [flags]
```

### Options

```text
      --example string   include a working example (lookup)
  -h, --help             help for initialize
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools composite-rest status

Inspect local tools, contracts and generated files

```text
vmcp-tools composite-rest status [flags]
```

### Options

```text
  -h, --help            help for status
  -o, --output string   json or yaml
      --tool string     focus on one tool (generation and package state remain project-wide)
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
