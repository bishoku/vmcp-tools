//go:build !darwin && !linux

package app

import "os"

func lockProject() (func(), error) {
	lock, err := os.OpenFile(".vmcp-project.lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	lock.Close()
	return func() { os.Remove(lock.Name()) }, nil
}
