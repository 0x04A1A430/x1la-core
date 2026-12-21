package splithttp

import (
	"io"
	"net"
	"sync/atomic"
	"time"

	"github.com/xtls/xray-core/common/buf"
)

type splitConn struct {
	writer        io.WriteCloser
	reader        io.ReadCloser
	remoteAddr    net.Addr
	localAddr     net.Addr
	onClose       func()
	muxKeepAlive  *RangeConfig
	muxKeepAliveB *RangeConfig
	lastWrite     atomic.Int64
}

// MuxKeepAlive reports how long, in seconds, this downlink may carry nothing
// before a Mux.Cool server should poke it. It is only set where the downlink is
// a long-lived response of its own, as in packet-up and stream-up, which is what
// CDN idle timers cut.
func (c *splitConn) MuxKeepAlive() (int32, int32) {
	if c.muxKeepAlive == nil {
		return 0, 0
	}
	return c.muxKeepAlive.From, c.muxKeepAlive.To
}

// MuxKeepAliveBytes reports how much padding to hide in each such poke, so that
// they do not all leave at one telling size.
func (c *splitConn) MuxKeepAliveBytes() (int32, int32) {
	if c.muxKeepAliveB == nil {
		return 0, 0
	}
	return c.muxKeepAliveB.From, c.muxKeepAliveB.To
}

// monotonicEpoch anchors downlink write times to the monotonic clock, so a
// wall-clock step cannot stretch or skip a KeepAlive.
var monotonicEpoch = time.Now()

func monotonicNow() int64 {
	return int64(time.Since(monotonicEpoch))
}

// markWritten records that the downlink carried something just now.
func (c *splitConn) markWritten() {
	c.lastWrite.Store(monotonicNow())
}

// DownlinkIdle reports how long this downlink has carried nothing.
func (c *splitConn) DownlinkIdle() time.Duration {
	return time.Duration(monotonicNow() - c.lastWrite.Load())
}

func (c *splitConn) Write(b []byte) (int, error) {
	n, err := c.writer.Write(b)
	c.markWritten()
	return n, err
}

func (c *splitConn) Read(b []byte) (int, error) {
	return c.reader.Read(b)
}

// JoinSize tells buf.NewWriter to join the Buffers of a MultiBuffer, this many bytes for a Write. Not in packet-up,
// where uploadWriter puts what it is given into Buffers again and they wait in a pipe to make a request.
func (c *splitConn) JoinSize() int32 {
	if _, packets := c.writer.(uploadWriter); packets {
		return 0
	}
	return 4 * buf.Size
}

func (c *splitConn) Close() error {
	if c.onClose != nil {
		c.onClose()
	}

	err := c.writer.Close()
	err2 := c.reader.Close()
	if err != nil {
		return err
	}

	if err2 != nil {
		return err
	}

	return nil
}

func (c *splitConn) LocalAddr() net.Addr {
	return c.localAddr
}

func (c *splitConn) RemoteAddr() net.Addr {
	return c.remoteAddr
}

func (c *splitConn) SetDeadline(t time.Time) error {
	// TODO cannot do anything useful
	return nil
}

func (c *splitConn) SetReadDeadline(t time.Time) error {
	// TODO cannot do anything useful
	return nil
}

func (c *splitConn) SetWriteDeadline(t time.Time) error {
	// TODO cannot do anything useful
	return nil
}
