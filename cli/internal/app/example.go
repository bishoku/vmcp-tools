package app

import (
	"errors"
	"os"
	"path/filepath"
)

// Populate the staging directory before making the example visible.
func installLookup(dir string) (err error) {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err = os.Chdir(dir); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Chdir(cwd)) }()
	p, err := loadProject()
	if err != nil {
		return err
	}
	p.Tools["lookup"] = toolSpec{Description: "Look up a customer.", Dependencies: []string{"customer"}}
	base := p.dir("lookup")
	if err = os.MkdirAll(filepath.Join(base, "testdata"), 0755); err != nil {
		return err
	}
	for file, source := range map[string]string{
		"handler.go":            lookupSource,
		"handler_test.go":       lookupTest,
		"testdata/success.json": `{"name":"found","input":{"id":"A"},"batches":[[{"name":"customer","args":{"id":"A"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}` + "\n",
	} {
		if err = os.WriteFile(filepath.Join(base, file), []byte(source), 0644); err != nil {
			return err
		}
	}
	return saveProject(p)
}

const lookupSource = `package lookup

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
	ID string ` + "`json:\"id\"`" + `
}

type Output struct {
	Name string ` + "`json:\"name\"`" + `
}

func Handle(c sdk.Context, in Input) (Output, error) {
	var out Output
	err := c.Call("customer", in, &out)
	return out, err
}
`

const lookupTest = `package lookup

import (
	"encoding/json"
	"testing"

	"github.com/bishoku/vmcp-tools/sdk"
)

func TestLookup(t *testing.T) {
	c := sdk.Context{Batch: func(req []sdk.Request) ([]json.RawMessage, error) {
		if len(req) != 1 || req[0].Name != "customer" || req[0].Args != (Input{ID: "A"}) {
			t.Fatalf("unexpected request: %+v", req)
		}
		return []json.RawMessage{json.RawMessage(` + "`{\"name\":\"Ada\"}`" + `)}, nil
	}}
	got, err := Handle(c, Input{ID: "A"})
	if err != nil || got.Name != "Ada" {
		t.Fatalf("got %+v, %v", got, err)
	}
}
`
