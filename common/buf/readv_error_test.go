//go:build !wasm && !openbsd
// +build !wasm,!openbsd

package buf

import (
	"errors"
	"syscall"
	"testing"
)

type failingMultiReader struct {
	err error
}

func (r *failingMultiReader) Init([]*Buffer)              {}
func (r *failingMultiReader) Clear()                      {}
func (r *failingMultiReader) Read(uintptr) (int32, error) { return 0, r.err }

type errorRawConn struct {
	err error
}

func (c *errorRawConn) Control(func(uintptr)) error { return nil }
func (c *errorRawConn) Read(f func(uintptr) bool) error {
	f(^uintptr(0))
	return c.err
}
func (c *errorRawConn) Write(func(uintptr) bool) error { return nil }

func TestReadVReaderPropagatesReadError(t *testing.T) {
	want := syscall.EBADF
	reader := &ReadVReader{
		rawConn: &errorRawConn{err: errors.New("raw wait failed")},
		mr:      &failingMultiReader{err: want},
	}
	reader.alloc.current = 1
	_, err := reader.readMulti()
	if !errors.Is(err, want) {
		t.Fatalf("readMulti error = %v, want %v", err, want)
	}
}

func TestReadVReaderPropagatesRawConnError(t *testing.T) {
	want := errors.New("raw wait failed")
	reader := &ReadVReader{
		rawConn: &errorRawConn{err: want},
		mr:      &failingMultiReader{},
	}
	_, err := reader.readMulti()
	if !errors.Is(err, want) {
		t.Fatalf("readMulti error = %v, want %v", err, want)
	}
}
