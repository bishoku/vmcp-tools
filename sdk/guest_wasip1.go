package sdk

import (
	"encoding/json"
	"errors"
	"unsafe"
)

//go:wasmimport vmcp_c0 exchange
func exchange(op uint32, p *byte, n uint32, out *byte, capacity uint32) int32

func send(op uint32, b []byte) ([]byte, error) {
	out := make([]byte, 256<<10)
	n := exchange(op, unsafe.SliceData(b), uint32(len(b)), unsafe.SliceData(out), uint32(len(out)))
	if n < 0 || int(n) > len(out) {
		return nil, errors.New("host rejected exchange")
	}
	return out[:n], nil
}
func batch(req []Request) ([]json.RawMessage, error) {
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	reply, err := send(1, b)
	if err != nil {
		return nil, err
	}
	var results []json.RawMessage
	err = json.Unmarshal(reply, &results)
	return results, err
}

// Run completes only successful calls. C0 treats a missing result as failure.
func Run[I, O any](fn func(Context, I) (O, error)) {
	b, err := send(0, nil)
	if err != nil {
		return
	}
	var in I
	if json.Unmarshal(b, &in) != nil {
		return
	}
	out, err := fn(Context{Batch: batch}, in)
	if err != nil {
		return
	}
	b, err = json.Marshal(out)
	if err == nil {
		_, _ = send(2, b)
	}
}
