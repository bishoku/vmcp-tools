// Package sdk provides the Go API for Composite REST plugins.
package sdk

import (
	"encoding/json"
	"errors"
	"sync"
)

// Request describes one declared REST dependency. Into must point to the reply destination.
type Request struct {
	Name string `json:"name"`
	Args any    `json:"args"`
	Into any    `json:"-"`
}

// Context is valid only during the current handler. Never retain it between calls.
type Context struct {
	Batch func([]Request) ([]json.RawMessage, error)
}

// Call invokes one named dependency and decodes its projected JSON response into the supplied destination.
func (c Context) Call(name string, args, into any) error {
	return c.Parallel(Request{name, args, into})
}

// Parallel submits a batch and decodes responses in request order. An error may leave earlier destinations populated.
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

// scoped makes all copies of a context expire together, including a saved
// Batch function. Closing waits for an in-flight exchange before returning.
func scoped(batch func([]Request) ([]json.RawMessage, error)) (Context, func()) {
	var mu sync.Mutex
	c := Context{Batch: func(req []Request) ([]json.RawMessage, error) {
		mu.Lock()
		defer mu.Unlock()
		if batch == nil {
			return nil, errors.New("invocation ended")
		}
		return batch(req)
	}}
	return c, func() { mu.Lock(); batch = nil; mu.Unlock() }
}
