package tcp

import (
	"context"
	"errors"
	stdnet "net"
	"testing"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/tls"
)

func TestDialBoundsTLSHandshakeWithoutCallerDeadline(t *testing.T) {
	old := tlsHandshakeTimeout
	tlsHandshakeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { tlsHandshakeTimeout = old })

	listener, err := stdnet.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverResult := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverResult <- err
			return
		}
		defer conn.Close()
		buffer := make([]byte, 4096)
		for {
			if _, err = conn.Read(buffer); err != nil {
				serverResult <- err
				return
			}
		}
	}()

	port := xnet.Port(listener.Addr().(*stdnet.TCPAddr).Port)
	settings := &internet.MemoryStreamConfig{
		ProtocolName:     "tcp",
		ProtocolSettings: &Config{},
		SecurityType:     "tls",
		SecuritySettings: &tls.Config{ServerName: "localhost"},
	}
	start := time.Now()
	conn, err := Dial(context.Background(), xnet.TCPDestination(xnet.LocalHostIP, port), settings)
	elapsed := time.Since(start)
	if err == nil {
		conn.Close()
		t.Fatal("blackholed TLS handshake unexpectedly succeeded")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Dial error = %v, want context deadline exceeded", err)
	}
	if elapsed > time.Second {
		t.Fatalf("Dial took %v, want the handshake timeout bounded", elapsed)
	}
	select {
	case <-serverResult:
	case <-time.After(time.Second):
		t.Fatal("server did not observe the timed out connection close")
	}
}
