// Package sdk is the experimental Go API for C0 plugins.
package sdk

import (
	"encoding/json"
	"errors"
)

type Request struct {
	Name string `json:"name"`
	Args any    `json:"args"`
	Into any    `json:"-"`
}
type Context struct {
	Batch func([]Request) ([]json.RawMessage, error)
}

func (c Context) Call(name string, args, into any) error {
	return c.Parallel(Request{name, args, into})
}
func (c Context) Parallel(req ...Request) error {
	replies, err := c.Batch(req)
	if err != nil {
		return err
	}
	if len(replies) != len(req) {
		return errors.New("unexpected response count")
	}
	for i, b := range replies {
		if err := json.Unmarshal(b, req[i].Into); err != nil {
			return err
		}
	}
	return nil
}
