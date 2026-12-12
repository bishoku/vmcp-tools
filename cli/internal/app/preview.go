package app

import (
	"fmt"

	"github.com/spf13/cobra"
)

type change struct {
	Action string `json:"action"`
	Path   string `json:"path"`
}

func previewFiles(files []projectFile) ([]change, error) {
	before, after, err := fileChanges(files)
	if err != nil {
		return nil, err
	}
	changes := []change{}
	for i, f := range after {
		action := "update"
		if f.data == nil {
			action = "delete"
		} else if before[i].data == nil {
			action = "add"
		}
		changes = append(changes, change{action, f.name})
	}
	return changes, nil
}
func printChanges(c *cobra.Command, files []projectFile) error {
	changes, err := previewFiles(files)
	if err != nil {
		return err
	}
	for _, f := range changes {
		fmt.Fprintln(c.OutOrStdout(), f.Action, f.Path)
	}
	return nil
}
func removeCommand() *cobra.Command {
	var c *cobra.Command
	var preview bool
	c = namedTool("remove", "Archive the handler and remove its export", func(n string) error {
		if !preview {
			return removeTool(n)
		}
		return archiveTool(n, func(dir, archive string, p project) error {
			files, err := persistencePlan(p, nil)
			if err != nil {
				return err
			}
			fmt.Fprintln(c.OutOrStdout(), "archive", dir, "->", archive)
			return printChanges(c, files)
		})
	})
	c.Flags().BoolVar(&preview, "dry-run", false, "preview the archive and generated file changes")
	return c
}
