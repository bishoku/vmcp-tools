<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# Configuration and authentication

[CLI reference](index.md) · [Usage guide](../../cli/MANAGEMENT.md#connect)

```sh
vmcp-tools config get-contexts
```

- [vmcp-tools auth](#vmcp-tools-auth)
- [vmcp-tools auth login](#vmcp-tools-auth-login)
- [vmcp-tools auth logout](#vmcp-tools-auth-logout)
- [vmcp-tools auth status](#vmcp-tools-auth-status)
- [vmcp-tools config](#vmcp-tools-config)
- [vmcp-tools config current-context](#vmcp-tools-config-current-context)
- [vmcp-tools config get-contexts](#vmcp-tools-config-get-contexts)
- [vmcp-tools config set-context](#vmcp-tools-config-set-context)
- [vmcp-tools config use-context](#vmcp-tools-config-use-context)

## vmcp-tools auth

Manage local management credentials

```text
vmcp-tools auth [flags] [command]
```

### Options

```text
  -h, --help            help for auth
  -o, --output string   json or yaml
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools auth login

Verify and store a management token in the OS keyring

```text
vmcp-tools auth login [flags]
```

### Options

```text
  -h, --help          help for login
      --token-stdin   read token from stdin
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml
```

## vmcp-tools auth logout

Delete local keyring entry

```text
vmcp-tools auth logout [flags]
```

### Options

```text
  -h, --help   help for logout
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml
```

## vmcp-tools auth status

Show identity returned by the control plane

```text
vmcp-tools auth status [flags]
```

### Options

```text
  -h, --help   help for status
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
  -o, --output string     json or yaml
```

## vmcp-tools config

Manage control-plane contexts

```text
vmcp-tools config [flags] [command]
```

### Options

```text
  -h, --help   help for config
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools config current-context

Print active context

```text
vmcp-tools config current-context [flags]
```

### Options

```text
  -h, --help   help for current-context
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools config get-contexts

List configured servers

```text
vmcp-tools config get-contexts [flags]
```

### Options

```text
  -h, --help   help for get-contexts
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools config set-context

Register a server (first context becomes active)

```text
vmcp-tools config set-context NAME [flags]
```

### Options

```text
      --ca-file string   additional PEM trust roots
  -h, --help             help for set-context
      --server string    base URL without /api/v1
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools config use-context

Select a context

```text
vmcp-tools config use-context NAME [flags]
```

### Options

```text
  -h, --help   help for use-context
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
