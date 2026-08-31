package bcs

import (
	"bytes"
	"io"
	"testing"
)

// chunkedReader returns data in small pieces per Read call — a valid io.Reader
// whose Read returns fewer than len(p) bytes (streams, bufio boundaries).
type chunkedReader struct {
	data []byte
	pos  int
	step int
}

func (c *chunkedReader) Read(p []byte) (int, error) {
	if c.pos >= len(c.data) {
		return 0, io.EOF
	}
	end := c.pos + c.step
	if end > len(c.data) {
		end = len(c.data)
	}
	if end-c.pos > len(p) {
		end = c.pos + len(p)
	}
	n := copy(p, c.data[c.pos:end])
	c.pos += n
	return n, nil
}

func TestDecodeStringShortReadDoesNotCorrupt(t *testing.T) {
	// Regression: chunk reads used r.Read (may return < chunkSize) instead of
	// io.ReadFull, so a short read left zero bytes spliced into the string.
	want := "abcdefghijklmnopqrst"
	data, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if _, err := NewDecoder(&chunkedReader{data: data, step: 3}).Decode(&got); err != nil {
		t.Fatalf("decode via chunked reader failed: %v", err)
	}
	if got != want {
		t.Fatalf("short-read decode corrupted string: got %q, want %q", got, want)
	}
}

func TestDecodeByteSliceShortReadDoesNotCorrupt(t *testing.T) {
	want := []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	data, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got []byte
	if _, err := NewDecoder(&chunkedReader{data: data, step: 5}).Decode(&got); err != nil {
		t.Fatalf("decode via chunked reader failed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("short-read decode corrupted []byte: got %q, want %q", got, want)
	}
}
