package splithttp

import (
	"net"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type poolTestConn struct {
	closed atomic.Bool
}

func (c *poolTestConn) Read([]byte) (int, error)         { return 0, net.ErrClosed }
func (c *poolTestConn) Write(b []byte) (int, error)      { return len(b), nil }
func (c *poolTestConn) Close() error                     { c.closed.Store(true); return nil }
func (c *poolTestConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *poolTestConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *poolTestConn) SetDeadline(time.Time) error      { return nil }
func (c *poolTestConn) SetReadDeadline(time.Time) error  { return nil }
func (c *poolTestConn) SetWriteDeadline(time.Time) error { return nil }

func TestH1UploadPoolExpiresIdleConnections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pool := newH1UploadPool()
		conn := &poolTestConn{}
		pool.Put(NewH1Conn(conn))
		time.Sleep(h1UploadIdleTimeout + time.Second)
		if got := pool.Get(); got != nil {
			t.Fatal("expired HTTP/1.1 upload connection was reused")
		}
		if !conn.closed.Load() {
			t.Fatal("expired HTTP/1.1 upload connection was not closed")
		}
	})
}

func TestH1UploadPoolCapsAndCloses(t *testing.T) {
	pool := newH1UploadPool()
	conns := make([]*poolTestConn, 0, h1UploadMaxIdle+2)
	for range h1UploadMaxIdle + 2 {
		conn := &poolTestConn{}
		conns = append(conns, conn)
		pool.Put(NewH1Conn(conn))
	}
	for i, conn := range conns {
		wantClosed := i >= h1UploadMaxIdle
		if got := conn.closed.Load(); got != wantClosed {
			t.Fatalf("pooled connection %d closed=%t, want %t", i, got, wantClosed)
		}
	}
	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	for i := range h1UploadMaxIdle {
		if !conns[i].closed.Load() {
			t.Fatalf("pooled connection %d was not closed by Close", i)
		}
	}
	if got := pool.Get(); got != nil {
		t.Fatal("closed pool returned a connection")
	}
	extra := &poolTestConn{}
	pool.Put(NewH1Conn(extra))
	if !extra.closed.Load() {
		t.Fatal("closed pool kept a new connection")
	}
}
