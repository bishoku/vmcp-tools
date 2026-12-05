package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"sync"
	"unsafe"
)

//go:wasmimport vmcp_c0 exchange
func exchange(op uint32, p *byte, n uint32, out *byte, capacity uint32) int32

// The host serializes entry into a reactor. Guard the scratch space as well
// for plugin code using goroutines. Never return a view into shared storage.
var scratch struct {
	sync.Mutex
	data [256 << 10]byte
}

func send(op uint32, b []byte) ([]byte, error) {
	scratch.Lock()
	defer scratch.Unlock()
	out := scratch.data[:]
	n := exchange(op, unsafe.SliceData(b), uint32(len(b)), unsafe.SliceData(out), uint32(len(out)))
	if n < 0 || int(n) > len(out) {
		clear(out)
		return nil, errors.New("host rejected exchange")
	}
	reply := bytes.Clone(out[:n])
	clear(out[:n])
	return reply, nil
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

// Run completes only successful calls. The host treats a missing result as failure.
func Run[I, O any](fn func(Context, I) (O, error)) {
	b, err := send(0, nil)
	if err != nil {
		return
	}
	var in I
	if json.Unmarshal(b, &in) != nil {
		return
	}
	ctx, end := scoped(batch)
	out, err := func() (O, error) { defer end(); return fn(ctx, in) }()
	if err != nil {
		return
	}
	b, err = json.Marshal(out)
	if err == nil {
		_, _ = send(2, b)
	}
}

// Reset runs between exclusive invocations. Run has already revoked the
// request context. Only SDK-owned storage is scrubbed, not the TinyGo heap.
func Reset() uint32 {
	scratch.Lock()
	defer scratch.Unlock()
	clear(scratch.data[:])
	return 0
}
