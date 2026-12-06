//go:build darwin || linux

package app

import (
	"os"
	"syscall"
)

// The kernel releases the directory lock even when Ctrl+C interrupts a prompt.
func lockProject() (func(), error) {
	dir, err := os.Open(".")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		dir.Close()
		return nil, err
	}
	return func() { dir.Close() }, nil
}
