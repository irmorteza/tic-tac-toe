package main

import (
	"net"

	"tictactoe/internal/protocol"
	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/session"
)

// serve accepts connections on ln and handles each on its own goroutine
// until Accept returns an error (e.g. the listener was closed).
func serve(ln net.Listener) error {
	l := &lobby.Lobby{}
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go session.Handle(l, protocol.NewConn(conn))
		// go session.Handle(l, conn)
	}
}
