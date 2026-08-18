package session_test

import (
	"context"
	"net"
	"testing"
	"time"

	"tictactoe/internal/protocol"
	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/session"
)

// newSimulatedPlayer creates an in-memory connected pair (via net.Pipe) and
// starts session.Handle on the server side, returning a protocol.Conn for
// the client side to drive the exchange. No real socket or net.Listener is
// involved -- this is what makes Handle testable on its own.
func newSimulatedPlayer(ctx context.Context, l *lobby.Lobby) *protocol.Conn {
	serverSide, clientSide := net.Pipe()
	go session.Handle(ctx, l, protocol.NewConn(serverSide)) // wrap before passing in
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

	a := newSimulatedPlayer(context.Background(), l)
	defer a.Close()
	if err := a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("a send join_game: %v", err)
	}

	if _, ok := mustReceive(t, a).(protocol.Waiting); !ok {
		t.Fatal("expected a to receive Waiting first")
	}

	b := newSimulatedPlayer(context.Background(), l)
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

	a := newSimulatedPlayer(context.Background(), l)
	defer a.Close()
	a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})
	mustReceive(t, a) // waiting

	b := newSimulatedPlayer(context.Background(), l)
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

	a := newSimulatedPlayer(context.Background(), l)
	defer a.Close()
	a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame})
	mustReceive(t, a) // waiting

	b := newSimulatedPlayer(context.Background(), l)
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

// TestHandleReturnsWhenContextCancelledWhileWaitingForPairing guards a
// blocking point that closing the connection can't reach: a lone player
// waiting to be paired is blocked on the lobby's channel, not on the conn,
// so Handle must watch ctx itself here or it hangs forever on shutdown.
func TestHandleReturnsWhenContextCancelledWhileWaitingForPairing(t *testing.T) {
	l := &lobby.Lobby{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverSide, clientSide := net.Pipe()
	serverConn := protocol.NewConn(serverSide)
	a := protocol.NewConn(clientSide)
	defer a.Close()

	done := make(chan struct{})
	go func() {
		session.Handle(ctx, l, serverConn)
		close(done)
	}()

	if err := a.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		t.Fatalf("a send join_game: %v", err)
	}
	if _, ok := mustReceive(t, a).(protocol.Waiting); !ok {
		t.Fatal("expected a to receive Waiting first")
	}

	cancel()
	// Stand-in for what serve()'s shutdown goroutine does in production:
	// close the registered conn after cancellation. Handle must wait for
	// this rather than closing serverConn on its own, so that whatever the
	// caller sends before closing (e.g. server_shutdown) always goes out
	// first -- see TestServeSendsServerShutdownToBothPlayersMidGame.
	serverConn.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Handle did not return within 2s of context cancellation while waiting for pairing")
	}
}
