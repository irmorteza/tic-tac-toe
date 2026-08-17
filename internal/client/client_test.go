package client_test

import (
	"net"
	"testing"

	"tictactoe/internal/client"
	"tictactoe/internal/protocol"
)

func startTestServer(t *testing.T) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		c := protocol.NewConn(conn)
		msg, err := c.Receive()
		if err != nil {
			return
		}
		if _, ok := msg.(protocol.JoinGame); ok {
			c.Send(protocol.Waiting{Type: protocol.TypeWaiting})
		}
	}()

	return ln.Addr().String()
}

func TestDialConnectsAndExchangesProtocolMessages(t *testing.T) {
	addr := startTestServer(t)

	conn, err := client.Dial(addr)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()

	if err := conn.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("Send: %v", err)
	}

	msg, err := conn.Receive()
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if _, ok := msg.(protocol.Waiting); !ok {
		t.Fatalf("got %#v, want Waiting", msg)
	}
}

func TestDialUnreachableAddressReturnsError(t *testing.T) {
	_, err := client.Dial("127.0.0.1:1")
	if err == nil {
		t.Fatal("expected error dialing an unreachable address, got nil")
	}
}
