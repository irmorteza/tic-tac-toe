package session_test

import (
	"net"
	"testing"

	"tictactoe/internal/protocol"
	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/session"
)

// newSimulatedPlayer creates an in-memory connected pair (via net.Pipe) and
// starts session.Handle on the server side, returning a protocol.Conn for
// the client side to drive the exchange. No real socket or net.Listener is
// involved -- this is what makes Handle testable on its own.
func newSimulatedPlayer(l *lobby.Lobby) *protocol.Conn {
	serverSide, clientSide := net.Pipe()
	go session.Handle(l, protocol.NewConn(serverSide)) // wrap before passing in
	return protocol.NewConn(clientSide)
}

func mustReceive(t *testing.T, c *protocol.Conn) any {
	t.Helper()
	msg, err := c.Receive()
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	return msg
}

func TestHandlePairsTwoPlayersWithGameStart(t *testing.T) {
	l := &lobby.Lobby{}

	a := newSimulatedPlayer(l)
	defer a.Close()
	if err := a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("a send join_game: %v", err)
	}

	if _, ok := mustReceive(t, a).(protocol.Waiting); !ok {
		t.Fatal("expected a to receive Waiting first")
	}

	b := newSimulatedPlayer(l)
	defer b.Close()
	if err := b.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("b send join_game: %v", err)
	}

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

func TestHandleRelaysMoveAsBoardUpdateToBoth(t *testing.T) {
	l := &lobby.Lobby{}

	a := newSimulatedPlayer(l)
	defer a.Close()
	a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})
	mustReceive(t, a) // waiting

	b := newSimulatedPlayer(l)
	defer b.Close()
	b.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})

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

func TestHandleSendsOpponentLeftOnDisconnect(t *testing.T) {
	l := &lobby.Lobby{}

	a := newSimulatedPlayer(l)
	defer a.Close()
	a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})
	mustReceive(t, a) // waiting

	b := newSimulatedPlayer(l)
	b.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})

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
