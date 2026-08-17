package session

import (
	"tictactoe/internal/protocol"
	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/room"
)

// Conn is what Handle needs to talk to one player: send and receive
// protocol messages, and close the connection when done. Satisfied by
// *protocol.Conn in production, and by any fake in tests.
type Conn interface {
	room.Sender // Send(msg any) error
	Receive() (any, error)
	Close() error
}

// Handle speaks the tic-tac-toe protocol on conn: waits for join_game,
// pairs via the lobby (sending waiting if no opponent is available yet),
// then relays moves into the resulting room until the client disconnects.
func Handle(l *lobby.Lobby, c Conn) {
	defer c.Close()
	// c := protocol.NewConn(conn)

	msg, err := c.Receive()
	if err != nil {
		return
	}
	if _, ok := msg.(protocol.JoinGame); !ok {
		c.Send(protocol.Error{Type: protocol.TypeError, Message: "expected join_game"})
		return
	}

	pairedCh := l.Join(c)

	var r *room.Room
	select {
	case r = <-pairedCh:
	default:
		if err := c.Send(protocol.Waiting{Type: protocol.TypeWaiting}); err != nil {
			return
		}
		r = <-pairedCh
	}

	for {
		msg, err := c.Receive()
		if err != nil {
			r.Leave(c)
			return
		}

		mv, ok := msg.(protocol.Move)
		if !ok {
			c.Send(protocol.Error{Type: protocol.TypeError, Message: "expected move"})
			continue
		}

		if err := r.ApplyMove(c, mv.Row, mv.Col); err != nil {
			r.Leave(c)
			return
		}
	}
}
