//go:build darwin || linux

package terminals

import (
	"bytes"
	"testing"
)

func TestRingKeepsEverythingBeforeItWraps(t *testing.T) {
	r := newRing()
	r.write([]byte("one\n"))
	r.write([]byte("two"))

	if got := string(r.snapshot()); got != "one\ntwo" {
		t.Fatalf("snapshot = %q", got)
	}
}

func TestRingDropsTheOldestBytesAndThePartialFirstLine(t *testing.T) {
	r := newRing()
	line := bytes.Repeat([]byte("x"), 1023)
	line = append(line, '\n')
	for range ringSize/len(line) + 3 {
		r.write(line)
	}
	r.write([]byte("tail"))

	got := r.snapshot()
	if len(got) > ringSize {
		t.Fatalf("snapshot has %d bytes, more than the ring", len(got))
	}
	if !bytes.HasSuffix(got, []byte("\ntail")) {
		t.Fatalf("snapshot does not end with the newest bytes")
	}
	if !bytes.HasPrefix(got, line) {
		t.Fatalf("snapshot does not start at a line boundary")
	}
}

func TestRingKeepsTheEndOfAnOversizedWrite(t *testing.T) {
	r := newRing()
	big := append(bytes.Repeat([]byte("a"), ringSize), []byte("\nend")...)
	r.write(big)

	if got := r.snapshot(); string(got) != "end" {
		t.Fatalf("snapshot = %q", got)
	}
}
