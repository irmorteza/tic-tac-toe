// Package room owns a single paired game: two players, one board, one
// mutex. It validates moves via internal/game, broadcasts board_update to
// both players, and notifies the remaining player if one disconnects.
package room

import (
	"sync"

	"tictactoe/internal/game"
	"tictactoe/internal/protocol"
)

// Sender pushes a protocol message to one player. Satisfied by
// *protocol.Conn in production and by fakes in tests.
type Sender interface {
	Send(msg any) error
}

type player struct {
	symbol string
	sender Sender
}

// Room owns one game's state: two players and a board, guarded by a mutex.
type Room struct {
	mu      sync.Mutex
	players [2]player
	board   game.Board
	turn    int
	counter int
	over    bool
}

// New pairs a and b into a new Room, assigns symbols (a moves first as X,
// b is O), and immediately sends game_start to both.
func New(a, b Sender) *Room {
	r := &Room{
		players: [2]player{
			{symbol: game.MarkX, sender: a},
			{symbol: game.MarkO, sender: b},
		},
	}

	r.players[0].sender.Send(protocol.GameStart{
		Type: protocol.TypeGameStart, Symbol: game.MarkX, Opponent: game.MarkO, Turn: game.MarkX, Counter: 0,
	})
	r.players[1].sender.Send(protocol.GameStart{
		Type: protocol.TypeGameStart, Symbol: game.MarkO, Opponent: game.MarkX, Turn: game.MarkX, Counter: 0,
	})

	return r
}

// ApplyMove applies row/col as a move from sender. On success it broadcasts
// board_update to both players, unless the move just ended the game, in
// which case it broadcasts game_over (carrying the final board) instead.
// On failure it sends an error back to sender only.
func (r *Room) ApplyMove(sender Sender, row, col int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.over {
		return sender.Send(protocol.Error{Type: protocol.TypeError, Message: "game is already over"})
	}

	current := r.players[r.turn]
	if current.sender != sender {
		return sender.Send(protocol.Error{Type: protocol.TypeError, Message: "not your turn"})
	}

	updated, err := game.ApplyMove(r.board, row, col, current.symbol)
	if err != nil {
		return sender.Send(protocol.Error{Type: protocol.TypeError, Message: err.Error()})
	}

	r.board = updated
	r.counter++
	r.turn = 1 - r.turn

	winner, done := game.CheckWinner(r.board)

	var firstErr error
	if done {
		r.over = true
		for _, p := range r.players {
			result := "draw"
			if winner != "" {
				result = "lose"
				if winner == p.symbol {
					result = "win"
				}
			}
			msg := protocol.GameOver{Type: protocol.TypeGameOver, Result: result, Board: r.board}
			if err := p.sender.Send(msg); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}

	update := protocol.BoardUpdate{
		Type:    protocol.TypeBoardUpdate,
		Board:   r.board,
		Turn:    r.players[r.turn].symbol,
		Counter: r.counter,
	}
	for _, p := range r.players {
		if err := p.sender.Send(update); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

// Leave notifies the other player that sender disconnected and ends the room.
func (r *Room) Leave(sender Sender) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.over {
		return
	}
	r.over = true

	for _, p := range r.players {
		if p.sender != sender {
			p.sender.Send(protocol.OpponentLeft{Type: protocol.TypeOpponentLeft})
		}
	}
}
