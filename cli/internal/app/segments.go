package app

import (
	"bytes"
	"encoding/binary"
	"sort"
)

// coalesceGoData is only used on freshly linked Go reactors with private,
// zero-initialized memory. Never rewrite an uploaded artifact. Without a data
// count section, valid code cannot refer to individual data segment indices.
// Preserve unknown layouts verbatim.
func coalesceGoData(wasm []byte) []byte {
	if !bytes.HasPrefix(wasm, []byte("\x00asm\x01\x00\x00\x00")) {
		return wasm
	}
	rest := wasm[8:]
	start, end := 0, 0
	var data []byte
	for len(rest) > 0 {
		id := rest[0]
		pos := len(wasm) - len(rest)
		rest = rest[1:]
		payload, ok := takeVector(&rest)
		if !ok || id == 12 {
			return wasm
		}
		if id == 11 {
			if start != 0 {
				return wasm
			}
			start, end, data = pos, len(wasm)-len(rest), payload
		}
	}
	merged := mergeActive(data)
	if merged == nil {
		return wasm
	}
	out := append([]byte(nil), wasm[:start+1]...)
	out = appendVector(out, merged)
	return append(out, wasm[end:]...)
}

func takeVector(src *[]byte) ([]byte, bool) {
	n, k := binary.Uvarint(*src)
	if k <= 0 || k > 5 || n > uint64(len(*src)-k) {
		return nil, false
	}
	b := (*src)[k : k+int(n)]
	*src = (*src)[k+int(n):]
	return b, true
}

func appendVector(dst, b []byte) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(b))), b...)
}

func mergeActive(data []byte) []byte {
	count, k := binary.Uvarint(data)
	if k <= 0 || k > 5 || count < 2 {
		return nil
	}
	data = data[k:]
	type segment struct {
		offset       uint64
		header, body []byte
	}
	var segments []segment
	var out, header, body []byte
	var end, groups, padding uint64
	flush := func() { out = appendVector(append(out, header...), body); groups++ }
	for i := uint64(0); i < count; i++ {
		// Active memory 0, i32.const nonnegative signed LEB128 offset, end.
		if len(data) < 4 || data[0] != 0 || data[1] != 0x41 {
			return nil
		}
		offset, n := binary.Uvarint(data[2:])
		if n <= 0 || n > 5 || offset > 0x7fffffff || len(data) < n+3 || data[n+1]&0x40 != 0 || data[n+2] != 0x0b {
			return nil
		}
		h := data[:n+3]
		data = data[n+3:]
		b, ok := takeVector(&data)
		if !ok || len(b) == 0 {
			return nil
		}
		segments = append(segments, segment{offset, h, b})
	}
	if len(data) != 0 {
		return nil
	}
	sort.Slice(segments, func(i, j int) bool { return segments[i].offset < segments[j].offset })
	for i, seg := range segments {
		offset, h, b := seg.offset, seg.header, seg.body
		if offset < end {
			return nil
		}
		gap := offset - end
		if i == 0 || gap > 256 || padding+gap > 1<<20 {
			if i != 0 {
				flush()
			}
			header = h
			body = nil
		} else {
			body = append(body, make([]byte, gap)...)
			padding += gap
		}
		body = append(body, b...)
		end = offset + uint64(len(b))
	}
	flush()
	if groups == count {
		return nil
	}
	return append(binary.AppendUvarint(nil, groups), out...)
}
