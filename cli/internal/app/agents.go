package app

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/spf13/cobra"
)

// Include the hidden project instruction directories in installed binaries.
//
//go:embed scaffold/*.md scaffold/.github/*.md scaffold/.agents/skills/*/SKILL.md scaffold/.agents/skills/*/references/*.md
var guides embed.FS

func agentCommands() *cobra.Command {
	group := &cobra.Command{Use: "agents", Short: "Manage repository-local instructions for coding agents"}
	var preview, update bool
	initCmd := &cobra.Command{
		Use: "init", Short: "Add missing agent guides to an existing vmcp.yaml project",
		Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			if _, err := loadProject(); err != nil {
				return fmt.Errorf("run in a managed plugin directory: %w", err)
			}
			return syncGuides(".", preview, update, c.OutOrStdout())
		}}
	initCmd.Flags().BoolVar(&update, "update", false, "also refresh recognized unmodified bundled guides")
	initCmd.Flags().BoolVar(&preview, "dry-run", false, "preview files without writing them")
	group.AddCommand(initCmd, &cobra.Command{
		Use: "show PATH", Short: "Print a bundled guide for comparison or manual merging",
		Args: cobra.ExactArgs(1), RunE: func(c *cobra.Command, a []string) error {
			data, err := guides.ReadFile("scaffold/" + a[0])
			if err != nil {
				return err
			}
			_, err = c.OutOrStdout().Write(data)
			return err
		}})
	return group
}

func installGuides(dir string, preview bool, out io.Writer) error {
	return syncGuides(dir, preview, false, out)
}
func syncGuides(dir string, preview, update bool, out io.Writer) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	source, err := fs.Sub(guides, "scaffold")
	if err != nil {
		return err
	}
	var missing, custom, outdated []string
	// Check all paths before creating anything. Preserve local instructions and
	// reject symlinked directories, even when their target is inside the project.
	err = fs.WalkDir(source, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := root.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, path)
			return nil
		}
		if err != nil {
			return err
		}
		if entry.IsDir() && info.IsDir() {
			return nil
		}
		if entry.IsDir() || !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected file type at %s", path)
		}
		local, err := root.ReadFile(path)
		if err != nil {
			return err
		}
		bundled, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		if bytes.Equal(local, bundled) {
			fmt.Fprintln(out, "Current ", path)
		} else if update && knownGuide(path, local) {
			outdated = append(outdated, path)
		} else {
			custom = append(custom, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, path := range missing {
		info, err := fs.Stat(source, path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			if !preview {
				if err = root.Mkdir(path, 0755); err != nil {
					return err
				}
			}
			continue
		}
		if preview {
			fmt.Fprintln(out, "Would add", path)
			continue
		}
		data, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		f, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return err
		}
		_, writeErr := f.Write(data)
		if err = errors.Join(writeErr, f.Close()); err != nil {
			return errors.Join(err, root.Remove(path))
		}
		fmt.Fprintln(out, "Added   ", path)
	}
	for _, file := range outdated {
		if preview {
			fmt.Fprintln(out, "Would update", file)
			continue
		}
		data, err := fs.ReadFile(source, file)
		if err != nil {
			return err
		}
		if err = replaceGuide(root, file, data); err != nil {
			return err
		}
		fmt.Fprintln(out, "Updated ", file)
	}
	for _, path := range custom {
		fmt.Fprintf(out, "Preserving %s. Compare with vmcp-tools composite-rest agents show %s\n", path, path)
	}
	if len(custom) > 0 {
		fmt.Fprintln(out, "Merge relevant guidance into your existing instructions. Point agent entry files to AGENT.md and link the skills under .agents/skills/.")
	}
	return nil
}
