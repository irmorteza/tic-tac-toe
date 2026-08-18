package main

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"

	"tictactoe/internal/protocol"
	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/session"
)

// serve accepts connections on ln and handles each on its own goroutine
// until ctx is cancelled or Accept returns an unexpected error. On
// cancellation it stops accepting, tells every connected client the server
// is shutting down, and waits for their sessions to finish before returning.
func serve(ctx context.Context, ln net.Listener) error {
	l := &lobby.Lobby{}

	var (
		mu    sync.Mutex
		conns = make(map[*protocol.Conn]struct{})
	)

	go func() {
		<-ctx.Done()
		ln.Close()

		mu.Lock()
		defer mu.Unlock()
		log.Printf("shutting down, waiting for %d active connection(s)", len(conns))

		// Two passes: every client must have server_shutdown queued on its
		// stream before any connection closes. Otherwise closing one player's
		// conn triggers room.Leave's opponent_left on the other, and that can
		// reach them before their own server_shutdown does.
		for c := range conns {
			c.Send(protocol.ServerShutdown{Type: protocol.TypeServerShutdown})
		}
		for c := range conns {
			c.Close()
		}
	}()

	var wg sync.WaitGroup
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil && errors.Is(err, net.ErrClosed) {
				wg.Wait()
				return nil
			}
			return err
		}

		c := protocol.NewConn(conn)

		mu.Lock()
		conns[c] = struct{}{}
		mu.Unlock()

		wg.Add(1)
		go func() {
			defer wg.Done()
			session.Handle(ctx, l, c)
			mu.Lock()
			delete(conns, c)
			mu.Unlock()
		}()
	}
}
