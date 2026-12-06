package sdk

import (
	"encoding/json"
	"testing"
)

func TestExpiredCopy(t *testing.T) {
	calls := 0
	c, end := scoped(func([]Request) ([]json.RawMessage, error) { calls++; return nil, nil })
	saved := c.Batch
	if _, err := saved(nil); err != nil {
		t.Fatal(err)
	}
	end()
	if _, err := saved(nil); err == nil || calls != 1 {
		t.Fatal("stale callback reached host")
	}
}
