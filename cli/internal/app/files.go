package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/spf13/cobra"
)

// Reject linked output directories before mutating generated files or archives.
func localDestination(path string) error {
	if !filepath.IsLocal(path) {
		return fmt.Errorf("expected project-relative path %s", path)
	}
	for current := filepath.Clean(path); current != "."; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("linked output path %s", current)
		}
	}
	return nil
}

type projectFile struct {
	name string
	data []byte
}

func (f projectFile) write() error {
	if f.data == nil {
		return os.Remove(f.name)
	}
	if err := os.MkdirAll(filepath.Dir(f.name), 0755); err != nil {
		return err
	}
	return replaceGenerated(f.name, f.data)
}

// Validate destinations before writing. Restore earlier files on a later failure.
func commitFiles(files []projectFile) error {
	before, after, err := fileChanges(files)
	if err != nil {
		return err
	}
	for i, f := range after {
		if err := f.write(); err != nil {
			for j := i - 1; j >= 0; j-- {
				err = errors.Join(err, before[j].write())
			}
			return err
		}
	}
	return nil
}
func fileChanges(files []projectFile) ([]projectFile, []projectFile, error) {
	var before, after []projectFile
	for _, f := range files {
		if err := localDestination(f.name); err != nil {
			return nil, nil, err
		}
		info, err := os.Lstat(f.name)
		var old []byte
		if err == nil {
			if !info.Mode().IsRegular() {
				return nil, nil, fmt.Errorf("expected regular file %s", f.name)
			}
			old, err = os.ReadFile(f.name)
			if err != nil {
				return nil, nil, err
			}
			if filepath.Ext(f.name) == ".go" && !bytes.HasPrefix(old, []byte(dependency.Header)) {
				return nil, nil, fmt.Errorf("refusing to replace hand-written %s", f.name)
			}
		} else if !os.IsNotExist(err) {
			return nil, nil, err
		}
		if bytes.Equal(old, f.data) {
			continue
		}
		before = append(before, projectFile{f.name, old})
		after = append(after, f)
	}
	return before, after, nil
}

// Hold one project lock across read, remote resolution, regeneration and rollback.
func serializeProjectWrites(group *cobra.Command) {
	for _, c := range group.Commands() {
		if c.Name() == "agents" {
			continue
		}
		if c.HasSubCommands() {
			serializeProjectWrites(c)
			continue
		}
		switch c.Name() {
		case "initialize", "validate", "search", "inspect", "diff":
			continue
		}
		if c.RunE == nil {
			continue
		}
		action := c.RunE
		c.RunE = func(cmd *cobra.Command, args []string) error {
			if watch, _ := cmd.Flags().GetBool("watch"); watch {
				return action(cmd, args)
			}
			if _, err := os.Stat(config); os.IsNotExist(err) {
				return action(cmd, args)
			}
			unlock, err := lockProject()
			if err != nil {
				return fmt.Errorf("lock project: %w", err)
			}
			defer unlock()
			if cmd.Name() == "build" || (cmd.Name() == "publish" && !cmd.Flags().Changed("expect-sha256")) {
				for _, name := range []string{"plugin.vmcp", "plugin.wasm"} {
					if err := localDestination(artifact(name)); err != nil {
						return err
					}
					if err := os.Remove(artifact(name)); err != nil && !os.IsNotExist(err) {
						return err
					}
				}
			}
			return action(cmd, args)
		}
	}
}
