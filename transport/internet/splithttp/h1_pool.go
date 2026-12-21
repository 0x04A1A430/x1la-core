package splithttp

import (
	"errors"
	"sync"
	"time"

	"github.com/xtls/xray-core/common/net"
)

const (
	h1UploadMaxIdle     = 16
	h1UploadIdleTimeout = net.ConnIdleTimeout
)

type h1IdleConn struct {
	conn  *H1Conn
	since time.Time
}

// h1UploadPool keeps a bounded set of HTTP/1.1 packet-up connections alive
// between POSTs. Idle entries expire so a closed or vanished peer does not
// stay in the process until the next GC, and Close releases the whole pool
// when the owning XMUX client retires.
type h1UploadPool struct {
	mu     sync.Mutex
	idle   []h1IdleConn
	closed bool
}

func newH1UploadPool() *h1UploadPool {
	return &h1UploadPool{}
}

func (p *h1UploadPool) Get() *H1Conn {
	if p == nil {
		return nil
	}
	now := time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	for len(p.idle) > 0 {
		last := len(p.idle) - 1
		entry := p.idle[last]
		p.idle = p.idle[:last]
		if now.Sub(entry.since) > h1UploadIdleTimeout {
			_ = entry.conn.Close()
			continue
		}
		return entry.conn
	}
	return nil
}

func (p *h1UploadPool) Put(conn *H1Conn) {
	if conn == nil {
		return
	}
	if p == nil {
		_ = conn.Close()
		return
	}
	now := time.Now()
	p.mu.Lock()
	if p.closed || len(p.idle) >= h1UploadMaxIdle {
		p.mu.Unlock()
		_ = conn.Close()
		return
	}
	p.idle = append(p.idle, h1IdleConn{conn: conn, since: now})
	p.mu.Unlock()
}

func (p *h1UploadPool) Close() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	p.closed = true
	idle := p.idle
	p.idle = nil
	p.mu.Unlock()
	var errs []error
	for _, entry := range idle {
		if err := entry.conn.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
