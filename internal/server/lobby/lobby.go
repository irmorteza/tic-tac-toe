// Package lobby pairs incoming players FIFO: at most one player waits at a
// time, and the next arrival completes the pair into a new room.Room.
package lobby

import (
	"sync"

	"tictactoe/internal/server/room"
)

type waiter struct {
	sender room.Sender
	paired chan *room.Room
}

// Lobby pairs incoming players FIFO.
type Lobby struct {
	mu      sync.Mutex
	waiting *waiter
}

// Join registers sender as wanting to play. If another sender is already
// waiting, both are immediately paired into a new Room and each caller's
// channel receives it right away. Otherwise sender becomes the new waiting
// player, and the returned channel receives a Room once someone else joins.
func (l *Lobby) Join(sender room.Sender) <-chan *room.Room {
	l.mu.Lock()
	defer l.mu.Unlock()

	ch := make(chan *room.Room, 1)

	if l.waiting == nil {
		l.waiting = &waiter{sender: sender, paired: ch}
		return ch
	}

	other := l.waiting
	l.waiting = nil

	r := room.New(other.sender, sender)
	other.paired <- r
	ch <- r
	return ch
}
