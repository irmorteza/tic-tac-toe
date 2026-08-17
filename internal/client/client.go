// Package client provides the client-side connection to the tic-tac-toe
// server: dial in, then send/receive protocol messages.
package client

import (
	"net"

	"tictactoe/internal/protocol"
)

// Dial connects to the tic-tac-toe server at addr.
func Dial(addr string) (*protocol.Conn, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return protocol.NewConn(c), nil
}
