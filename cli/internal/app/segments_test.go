package app

import (
	"bytes"
	"testing"
)

func TestMergeActive(t *testing.T) {
	header := []byte("\x00asm\x01\x00\x00\x00")
	wrap := func(data []byte) []byte { return append(appendVector(append(header, 11), data), 0, 1, 0) }
	pair := []byte{2, 0, 65, 1, 11, 1, 42, 0, 65, 4, 11, 1, 43}
	want := wrap([]byte{1, 0, 65, 1, 11, 4, 42, 0, 0, 43})
	if got := coalesceGoData(wrap(pair)); !bytes.Equal(got, want) {
		t.Fatalf("%x", got)
	}
	for _, bad := range [][]byte{
		append(wrap(pair), 12, 1, 2), wrap(pair[:10]), wrap(append(pair, 0)),
		wrap([]byte{2, 1, 1, 42, 0, 65, 4, 11, 1, 43}),
		wrap([]byte{2, 0, 65, 1, 11, 1, 42, 0, 65, 1, 11, 1, 43}),
		wrap([]byte{2, 0, 65, 1, 11, 1, 42, 0, 65, 127, 11, 1, 43}),
	} {
		if !bytes.Equal(coalesceGoData(bad), bad) {
			t.Fatalf("changed unsupported layout %x", bad)
		}
	}
}

func FuzzCoalesce(f *testing.F) {
	f.Add([]byte{2, 0, 65, 1, 11, 1, 42, 0, 65, 4, 11, 1, 43})
	f.Fuzz(func(t *testing.T, b []byte) { coalesceGoData(appendVector([]byte("\x00asm\x01\x00\x00\x00\x0b"), b)) })
}

func TestUnsortedActiveSegments(t *testing.T) {
	got := mergeActive([]byte{2, 0, 65, 4, 11, 1, 43, 0, 65, 1, 11, 1, 42})
	want := []byte{1, 0, 65, 1, 11, 4, 42, 0, 0, 43}
	if !bytes.Equal(got, want) {
		t.Fatalf("%x", got)
	}
}
