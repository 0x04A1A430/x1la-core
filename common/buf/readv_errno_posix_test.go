//go:build !windows && !wasm && !illumos && !openbsd
// +build !windows,!wasm,!illumos,!openbsd

package buf

import "testing"

func TestPosixReaderReturnsReadErrno(t *testing.T) {
	reader := &posixReader{}
	bs := []*Buffer{New()}
	defer ReleaseMulti(MultiBuffer(bs))
	reader.Init(bs)
	_, err := reader.Read(^uintptr(0))
	reader.Clear()
	if err == nil {
		t.Fatal("readv on an invalid descriptor returned no error")
	}
}
