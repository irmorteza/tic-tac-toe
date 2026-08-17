package main

import (
	"net"
	"testing"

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
	t.Cleanup(func() { ln.Close() })
	go serve(ln)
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
