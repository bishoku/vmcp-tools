package app

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

type watchState struct{ source, fixtures string }

// Only tool testdata JSON is reusable across builds. Keep the package local
// to this invocation and rebuild on compiler replacement or source changes.
func watchInputs(compiler string) (watchState, error) {
	src, fixtures := sha256.New(), sha256.New()
	paths, err := toolchain(compiler)
	if err != nil {
		return watchState{}, err
	}
	for _, name := range []string{"go", "tinygo", "wasm-opt"} {
		if path := paths[name]; path != "" {
			info, e := os.Stat(path)
			if e != nil {
				return watchState{}, e
			}
			fmt.Fprintf(src, "%q %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		}
	}
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == "dist" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := filepath.Ext(path)
		if path != config && path != "go.mod" && path != "go.sum" && path != "go.work" && path != "go.work.sum" && ext != ".go" && ext != ".json" {
			return nil
		}
		b, e := os.ReadFile(path)
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil {
			return e
		}
		h := src
		if match, _ := filepath.Match("internal/tools/*/testdata/*.json", filepath.ToSlash(path)); match {
			h = fixtures
		}
		fmt.Fprintf(h, "%q %x\n", path, sha256.Sum256(b))
		return nil
	})
	return watchState{string(src.Sum(nil)), string(fixtures.Sum(nil))}, err
}

func watchMocks(c *cobra.Command, compiler, tool, filter string) error {
	if !managed() {
		return errors.New("--watch requires vmcp.yaml")
	}
	dir, err := os.MkdirTemp("", "vmcp-watch-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "plugin.vmcp")
	var last watchState
	var built string
	ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt)
	defer stop()
	tick := time.NewTicker(600 * time.Millisecond)
	defer tick.Stop()
	for {
		next, e := watchInputs(compiler)
		if e != nil {
			return e
		}
		if next != last {
			unlock, e := lockProject()
			if e != nil {
				fmt.Fprintln(c.ErrOrStderr(), "Waiting for project lock:", e)
			} else {
				last = next
				if built != next.source {
					built = ""
					fmt.Fprintln(c.ErrOrStderr(), "Building", compiler)
					e = buildWatched(compiler, file)
					if e == nil {
						built = next.source
					}
				}
				if e == nil {
					e = mockFile(file, "", tool, filter)
				}
				unlock()
				if e != nil {
					fmt.Fprintln(c.ErrOrStderr(), e)
				}
				fmt.Fprintln(c.ErrOrStderr(), "Watching project files. Press Ctrl+C to stop.")
			}
		}
		select {
		case <-ctx.Done():
			return c.Context().Err()
		case <-tick.C:
		}
	}
}
func buildWatched(compiler, file string) error {
	p, err := loadProject()
	if err != nil {
		return err
	}
	m, err := verificationManifest(p)
	if err != nil {
		return err
	}
	return buildManifest(compiler, true, file, m, os.Stderr)
}
