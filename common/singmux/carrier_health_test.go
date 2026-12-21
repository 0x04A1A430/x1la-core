package singmux

import (
	"context"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	X "github.com/xtls/xray-core/common/net"
	"golang.org/x/net/http2"
)

// discardAfterPingConn forwards bytes until the peer has acknowledged the
// initial HTTP/2 ping, then drains all later frames without answering them.
// The TCP connection stays open, so this models a silently dead carrier rather
// than a reset one.
type discardAfterPingConn struct {
	net.Conn
	discard atomic.Bool
}

func (c *discardAfterPingConn) Read(payload []byte) (int, error) {
	if c.discard.Load() {
		scratch := make([]byte, 512)
		for {
			if _, err := c.Conn.Read(scratch); err != nil {
				return 0, err
			}
		}
	}
	return c.Conn.Read(payload)
}

type silentH2Dialer struct {
	pingSeen chan struct{}
	once     sync.Once
}

func newSilentH2Dialer() *silentH2Dialer {
	return &silentH2Dialer{pingSeen: make(chan struct{})}
}

func (d *silentH2Dialer) DialContext(context.Context, X.Destination) (net.Conn, error) {
	clientConn, serverConn := net.Pipe()
	go func() {
		defer serverConn.Close()
		var header [2]byte
		if _, err := io.ReadFull(serverConn, header[:]); err != nil {
			return
		}
		discard := &discardAfterPingConn{Conn: serverConn}
		observed := &h2PingObserverConn{Conn: discard, onPing: func() {
			d.once.Do(func() { close(d.pingSeen) })
			discard.discard.Store(true)
		}}
		server := &http2.Server{}
		server.ServeConn(observed, &http2.ServeConnOpts{Handler: http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusOK)
		})})
	}()
	return clientConn, nil
}

func waitForClosed(t *testing.T, session clientSession, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !session.IsClosed() {
		if time.Now().After(deadline) {
			t.Fatal("dead carrier was not closed")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestH2MUXClientHealthCheckClosesSilentCarrier(t *testing.T) {
	dialer := newSilentH2Dialer()
	client, err := NewClient(Options{Dialer: dialer, Protocol: "h2mux", MaxConnections: 1})
	if err != nil {
		t.Fatal(err)
	}
	client.h2ReadIdleTimeout = 40 * time.Millisecond
	client.h2PingTimeout = 40 * time.Millisecond
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	session, err := client.createSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	select {
	case <-dialer.pingSeen:
	case <-ctx.Done():
		t.Fatal("initial H2MUX ping was not seen")
	}
	waitForClosed(t, session, time.Second)
}

func TestH2MUXServerHealthCheckClosesSilentCarrier(t *testing.T) {
	service := NewService(&echoDispatcher{target: make(chan X.Destination, 1)})
	service.h2ReadIdleTimeout = 40 * time.Millisecond
	service.h2PingTimeout = 40 * time.Millisecond
	defer service.Close()

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- service.NewConnection(ctx, serverConn) }()

	if err := writeCarrierRequest(clientConn, protocolH2MUX, nil); err != nil {
		t.Fatal(err)
	}
	go func() {
		// Valid HTTP/2 prior-knowledge preface and empty client SETTINGS, then
		// read frames without acknowledging server PINGs.
		_, _ = io.WriteString(clientConn, http2.ClientPreface)
		_, _ = clientConn.Write([]byte{0, 0, 0, 4, 0, 0, 0, 0, 0})
		_, _ = io.Copy(io.Discard, clientConn)
	}()

	select {
	case <-result:
	case <-ctx.Done():
		t.Fatal("silent H2MUX client carrier was not closed")
	}
}

type silentSMUXDialer struct{}

func (silentSMUXDialer) DialContext(context.Context, X.Destination) (net.Conn, error) {
	clientConn, serverConn := net.Pipe()
	go func() {
		defer serverConn.Close()
		if _, err := readCarrierRequest(serverConn); err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, serverConn)
	}()
	return clientConn, nil
}

func TestSMUXClientKeepAliveClosesSilentCarrier(t *testing.T) {
	client, err := NewClient(Options{Dialer: silentSMUXDialer{}, Protocol: "smux", MaxConnections: 1})
	if err != nil {
		t.Fatal(err)
	}
	client.smuxKeepAliveInterval = 20 * time.Millisecond
	client.smuxKeepAliveTimeout = 60 * time.Millisecond
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	session, err := client.createSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	waitForClosed(t, session, time.Second)
}

func TestSMUXServerKeepAliveClosesSilentCarrier(t *testing.T) {
	service := NewService(&echoDispatcher{target: make(chan X.Destination, 1)})
	service.smuxKeepAliveInterval = 20 * time.Millisecond
	service.smuxKeepAliveTimeout = 60 * time.Millisecond
	defer service.Close()

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- service.NewConnection(ctx, serverConn) }()
	if err := writeCarrierRequest(clientConn, protocolSMUX, nil); err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = io.Copy(io.Discard, clientConn) }()

	select {
	case <-result:
	case <-ctx.Done():
		t.Fatal("silent SMUX client carrier was not closed")
	}
}

func TestSMUXKeepAliveKeepsHealthyIdleCarrier(t *testing.T) {
	dispatcher := &echoDispatcher{target: make(chan X.Destination, 1)}
	service := NewService(dispatcher)
	service.smuxKeepAliveInterval = 20 * time.Millisecond
	service.smuxKeepAliveTimeout = 80 * time.Millisecond
	defer service.Close()

	client, err := NewClient(Options{
		Dialer:         &countingServiceDialer{service: service},
		Protocol:       "smux",
		MaxConnections: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.smuxKeepAliveInterval = 20 * time.Millisecond
	client.smuxKeepAliveTimeout = 80 * time.Millisecond
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	session, err := client.createSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	time.Sleep(3 * client.smuxKeepAliveTimeout)
	if session.IsClosed() {
		t.Fatal("healthy idle SMUX carrier was closed by keepalive")
	}
}
