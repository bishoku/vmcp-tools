package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/bishoku/vmcp-tools/cli/internal/dependency"
	"github.com/spf13/cobra"
)

const helpersFile = "generated_dependencies.go"

type projectFile struct {
	name string
	data []byte
}

func (f projectFile) write() error {
	if f.data == nil {
		return os.Remove(f.name)
	}
	return replaceGenerated(f.name, f.data)
}

// Validate destinations before writing. Restore earlier files on a later failure.
func commitFiles(files []projectFile) error {
	var before, after []projectFile
	for _, f := range files {
		info, err := os.Lstat(f.name)
		var old []byte
		if err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("expected regular file %s", f.name)
			}
			old, err = os.ReadFile(f.name)
			if err != nil {
				return err
			}
			if f.name == helpersFile && !bytes.HasPrefix(old, []byte(dependency.Header)) {
				return fmt.Errorf("refusing to replace hand-written %s", f.name)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		if bytes.Equal(old, f.data) {
			continue
		}
		before = append(before, projectFile{f.name, old})
		after = append(after, f)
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

// Hold one project lock across read, remote resolution, regeneration and rollback.
func serializeProjectWrites(group *cobra.Command) {
	for _, c := range group.Commands() {
		if c.HasSubCommands() {
			serializeProjectWrites(c)
			continue
		}
		switch c.Name() {
		case "initialize", "validate", "search", "diff":
			continue
		}
		if c.RunE == nil {
			continue
		}
		action := c.RunE
		c.RunE = func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(config); os.IsNotExist(err) {
				return action(cmd, args)
			}
			lock, err := os.OpenFile(".vmcp-project.lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return fmt.Errorf("lock project (check for a running command or stale lock): %w", err)
			}
			lock.Close()
			defer os.Remove(lock.Name())
			return action(cmd, args)
		}
	}
}
