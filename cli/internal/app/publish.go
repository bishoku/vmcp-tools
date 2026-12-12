package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/console"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/spf13/cobra"
)

func uploadMetadata(ui prompts, m management.Upload, batch bool) (management.Upload, error) {
	if m.Scope == "" && m.Team != "" {
		m.Scope = "team"
	}
	if !batch {
		var err error
		if m.Repository == "" {
			m.Repository, err = ui.ask("HTTPS source repository", "")
			if err != nil {
				return m, err
			}
		}
		if m.Scope == "" {
			m.Scope, err = ui.ask("Visibility (team or tenant)", "")
			if err != nil {
				return m, err
			}
			m.Scope = strings.ToLower(m.Scope)
		}
		if m.Scope == "team" && m.Team == "" {
			m.Team, err = ui.ask("Owner team slug", "")
			if err != nil {
				return m, err
			}
		}
	}
	return m, m.Validate()
}

func publishCommand(o *console.Options, prepare func() error) *cobra.Command {
	var meta management.Upload
	var batch bool
	var expected string
	var c *cobra.Command
	c = sourceCommand("publish", "Build a checked plugin and upload its version to the selected vMCP catalog", prepare, func(compiler string) error {
		client, err := o.Client()
		if err != nil {
			return err
		}
		ui := promptFor(c)
		m, err := uploadMetadata(ui, meta, batch)
		if err != nil {
			return err
		}
		dir, err := os.MkdirTemp("", "vmcp-publish-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "plugin.vmcp")
		fmt.Fprintln(ui.out, "Building and validating plugin.vmcp ...")
		if err = build(compiler, true, path); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var pkg struct {
			Manifest struct{ Name, Version string }
		}
		if err = json.Unmarshal(data, &pkg); err != nil {
			return err
		}
		if c.Flags().Changed("expect-sha256") {
			if expected == "" || !strings.EqualFold(expected, digest(data)) {
				return fmt.Errorf("SHA-256 mismatch: built %s; verify again before publishing", digest(data))
			}
			if managed() {
				for _, name := range []string{"plugin.vmcp", "plugin.wasm"} {
					if err = localDestination(artifact(name)); err != nil {
						return err
					}
				}
				if err = os.Remove(artifact("plugin.wasm")); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
		}
		if err = replaceGenerated(artifact("plugin.vmcp"), data); err != nil {
			return err
		}
		owner := m.Scope
		if m.Team != "" {
			owner += " " + m.Team
		}
		fmt.Fprintf(ui.out, "\nServer      %s\nPlugin      %s %s\nRepository  %s\nVisibility  %s\n", client.Server(), pkg.Manifest.Name, pkg.Manifest.Version, m.Repository, owner)
		if !batch {
			answer, err := ui.ask("Upload this version? (y/n)", "n")
			if err != nil {
				return err
			}
			if !yes(answer) {
				return errors.New("upload cancelled, built plugin.vmcp is available locally")
			}
		}
		result, err := client.Publish(c.Context(), m, data)
		if err != nil {
			return err
		}
		return console.Print(c, result)
	})
	c.Flags().StringVar(&meta.Repository, "repository", "", "HTTPS source repository URL")
	c.Flags().StringVar(&meta.Scope, "scope", "", "team or tenant visibility")
	c.Flags().StringVar(&meta.Team, "team", "", "owner team slug (implies team scope)")
	c.Flags().BoolVarP(&batch, "yes", "y", false, "upload without prompts using explicit metadata")
	c.Flags().StringVar(&expected, "expect-sha256", "", "require a matching verified package digest before upload")
	console.Output(c)
	return c
}
