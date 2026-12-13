<!-- Generated from Cobra. Run cd cli && go run ./internal/docgen to update. -->

# CLI reference

[Documentation](../README.md) · [Automation](../agents/structured-output.md) · [Diagnostics](../reference/diagnostics.md)

Use the full command path followed by `--help` for the installed version. Brackets indicate optional arguments. Global flags apply to subcommands. See [file effects](../concepts.md#which-commands-change-files) before running a command in a working tree.

- [Configuration and authentication](configuration.md)
- [Upstream catalog](upstream.md)
- [Projects and agent instructions](project.md)
- [Plugin tools](tools.md)
- [REST dependencies](dependencies.md)
- [Tests and WASM mocks](testing.md)
- [Verification and packaging](verification.md)
- [Publishing](publishing.md)

```sh
vmcp-tools version
```

- [vmcp-tools](#vmcp-tools)
- [vmcp-tools completion](#vmcp-tools-completion)
- [vmcp-tools completion bash](#vmcp-tools-completion-bash)
- [vmcp-tools completion fish](#vmcp-tools-completion-fish)
- [vmcp-tools completion powershell](#vmcp-tools-completion-powershell)
- [vmcp-tools completion zsh](#vmcp-tools-completion-zsh)
- [vmcp-tools help](#vmcp-tools-help)
- [vmcp-tools version](#vmcp-tools-version)

## vmcp-tools

Develop and manage vMCP resources

```text
vmcp-tools [flags] [command]
```

### Options

```text
      --context string    override active management context
  -h, --help              help for vmcp-tools
      --non-interactive   reject missing prompt inputs without reading the terminal
  -v, --version           version for vmcp-tools
```

## vmcp-tools completion

Generate the autocompletion script for vmcp-tools for the specified shell.
See each sub-command's help for details on how to use the generated script.

```text
vmcp-tools completion [flags] [command]
```

### Options

```text
  -h, --help   help for completion
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools completion bash

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(vmcp-tools completion bash)

To load completions for every new session, execute once:

#### Linux:

	vmcp-tools completion bash > /etc/bash_completion.d/vmcp-tools

#### macOS:

	vmcp-tools completion bash > $(brew --prefix)/etc/bash_completion.d/vmcp-tools

You will need to start a new shell for this setup to take effect.

```text
vmcp-tools completion bash
```

### Options

```text
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools completion fish

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	vmcp-tools completion fish | source

To load completions for every new session, execute once:

	vmcp-tools completion fish > ~/.config/fish/completions/vmcp-tools.fish

You will need to start a new shell for this setup to take effect.

```text
vmcp-tools completion fish [flags]
```

### Options

```text
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools completion powershell

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	vmcp-tools completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

```text
vmcp-tools completion powershell [flags]
```

### Options

```text
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools completion zsh

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(vmcp-tools completion zsh)

To load completions for every new session, execute once:

#### Linux:

	vmcp-tools completion zsh > "${fpath[1]}/_vmcp-tools"

#### macOS:

	vmcp-tools completion zsh > $(brew --prefix)/share/zsh/site-functions/_vmcp-tools

You will need to start a new shell for this setup to take effect.

```text
vmcp-tools completion zsh [flags]
```

### Options

```text
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools help

Help provides help for any command in the application.
Simply type vmcp-tools help [path to command] for full details.

```text
vmcp-tools help [command] [flags]
```

### Options

```text
  -h, --help   help for help
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```

## vmcp-tools version

Print CLI and plugin ABI versions

```text
vmcp-tools version [flags]
```

### Options

```text
  -h, --help   help for version
```

### Inherited options

```text
      --context string    override active management context
      --non-interactive   reject missing prompt inputs without reading the terminal
```
