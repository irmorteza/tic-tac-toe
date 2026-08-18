package main

import (
	"context"
	"net"
	"testing"
	"time"

	"tictactoe/internal/protocol"
)

func dialAndJoin(t *testing.T, addr string) *protocol.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	c := protocol.NewConn(conn)
	if err := c.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("send join_game: %v", err)
	}
	return c
}

func mustReceive(t *testing.T, c *protocol.Conn) any {
	t.Helper()
	msg, err := c.Receive()
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	return msg
}

func startTestServer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		ln.Close()
	})
	go serve(ctx, ln)
	return ln.Addr().String()
}

func TestServePairsTwoClientsWithGameStart(t *testing.T) {
	addr := startTestServer(t)

	a := dialAndJoin(t, addr)
	defer a.Close()

	waiting := mustReceive(t, a)
	if _, ok := waiting.(protocol.Waiting); !ok {
		t.Fatalf("a's first message is %#v, want Waiting", waiting)
	}

	b := dialAndJoin(t, addr)
	defer b.Close()

	aStart, ok := mustReceive(t, a).(protocol.GameStart)
	if !ok {
		t.Fatal("a did not receive GameStart")
	}
	bStart, ok := mustReceive(t, b).(protocol.GameStart)
	if !ok {
		t.Fatal("b did not receive GameStart")
	}

	if aStart.Symbol != "X" || bStart.Symbol != "O" {
		t.Fatalf("got symbols a=%q b=%q, want X/O", aStart.Symbol, bStart.Symbol)
	}
}

func TestServeRelaysMoveAsBoardUpdateToBoth(t *testing.T) {
	addr := startTestServer(t)

	a := dialAndJoin(t, addr)
	defer a.Close()
	mustReceive(t, a) // waiting

	b := dialAndJoin(t, addr)
	defer b.Close()

	mustReceive(t, a) // game_start
	mustReceive(t, b) // game_start

	if err := a.Send(protocol.Move{Type: protocol.TypeMove, Row: 0, Col: 0}); err != nil {
		t.Fatalf("send move: %v", err)
	}

	aUpdate, ok := mustReceive(t, a).(protocol.BoardUpdate)
	if !ok {
		t.Fatal("a did not receive BoardUpdate")
	}
	bUpdate, ok := mustReceive(t, b).(protocol.BoardUpdate)
	if !ok {
		t.Fatal("b did not receive BoardUpdate")
	}

	if aUpdate.Board[0][0] != "X" || bUpdate.Board[0][0] != "X" {
		t.Fatalf("board[0][0] = %q/%q, want X/X", aUpdate.Board[0][0], bUpdate.Board[0][0])
	}
	if aUpdate.Counter != 1 || bUpdate.Counter != 1 {
		t.Fatalf("counter = %d/%d, want 1/1", aUpdate.Counter, bUpdate.Counter)
	}
}

func TestServeSendsOpponentLeftOnDisconnect(t *testing.T) {
	addr := startTestServer(t)

	a := dialAndJoin(t, addr)
	defer a.Close()
	mustReceive(t, a) // waiting

	b := dialAndJoin(t, addr)

	mustReceive(t, a) // game_start
	mustReceive(t, b) // game_start

	b.Close()

	left, err := a.Receive()
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if _, ok := left.(protocol.OpponentLeft); !ok {
		t.Fatalf("got %#v, want OpponentLeft", left)
	}
}

func TestServeReturnsNilAfterContextCancelledWithNoClients(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- serve(ctx, ln) }()

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not return after context cancellation")
	}

	if _, err := net.Dial("tcp", ln.Addr().String()); err == nil {
		t.Fatal("expected dial to fail once the server has shut down")
	}
}

func TestServeSendsServerShutdownToWaitingClientAndCloses(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- serve(ctx, ln) }()

	a := dialAndJoin(t, ln.Addr().String())
	defer a.Close()
	mustReceive(t, a) // waiting

	cancel()

	msg, err := a.Receive()
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if _, ok := msg.(protocol.ServerShutdown); !ok {
		t.Fatalf("got %#v, want ServerShutdown", msg)
	}

	if _, err := a.Receive(); err == nil {
		t.Fatal("expected connection to be closed after server_shutdown")
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not return after context cancellation")
	}
}

func TestServeSendsServerShutdownToBothPlayersMidGame(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go serve(ctx, ln)

	a := dialAndJoin(t, ln.Addr().String())
	defer a.Close()
	mustReceive(t, a) // waiting

	b := dialAndJoin(t, ln.Addr().String())
	defer b.Close()

	mustReceive(t, a) // game_start
	mustReceive(t, b) // game_start

	cancel()

	aMsg := mustReceive(t, a)
	if _, ok := aMsg.(protocol.ServerShutdown); !ok {
		t.Fatalf("a got %#v, want ServerShutdown", aMsg)
	}
	bMsg := mustReceive(t, b)
	if _, ok := bMsg.(protocol.ServerShutdown); !ok {
		t.Fatalf("b got %#v, want ServerShutdown", bMsg)
	}
}
