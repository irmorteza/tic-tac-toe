// Package protocol defines the wire messages exchanged between the
// tic-tac-toe client and server: JSON structs, newline-delimited
// encode/decode functions, and a Conn helper that sends/receives them over
// a real connection. Both binaries import this package so they can never
// disagree on message shape.
package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// Message type discriminators, carried as the "type" field on every message.
const (
	TypeJoinGame       = "join_game"
	TypeMove           = "move"
	TypeWaiting        = "waiting"
	TypeGameStart      = "game_start"
	TypeBoardUpdate    = "board_update"
	TypeGameOver       = "game_over"
	TypeOpponentLeft   = "opponent_left"
	TypeError          = "error"
	TypeServerShutdown = "server_shutdown"
)

// Client -> server messages.

type JoinGame struct {
	Type string `json:"type"`
}

type Move struct {
	Type string `json:"type"`
	Row  int    `json:"row"`
	Col  int    `json:"col"`
}

// Server -> client messages.

type Waiting struct {
	Type string `json:"type"`
}

type GameStart struct {
	Type     string `json:"type"`
	Symbol   string `json:"symbol"`
	Opponent string `json:"opponent"`
	Turn     string `json:"turn"`
	Counter  int    `json:"counter"`
}

type BoardUpdate struct {
	Type    string       `json:"type"`
	Board   [3][3]string `json:"board"`
	Turn    string       `json:"turn"`
	Counter int          `json:"counter"`
}

type GameOver struct {
	Type   string       `json:"type"`
	Result string       `json:"result"`
	Board  [3][3]string `json:"board"`
}

type OpponentLeft struct {
	Type string `json:"type"`
}

type Error struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type ServerShutdown struct {
	Type string `json:"type"`
}

// Encode marshals msg as one line of JSON terminated with "\n".
func Encode(w io.Writer, msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("protocol: encode: %w", err)
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

// typeSniff extracts just the "type" discriminator so Decode knows which
// concrete struct to unmarshal the rest of the line into.
type typeSniff struct {
	Type string `json:"type"`
}

// Decode reads one newline-delimited JSON message from r and returns it as
// its matching concrete type (JoinGame, Move, GameOver, and so on).
func Decode(r *bufio.Reader) (any, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}

	var sniff typeSniff
	if err := json.Unmarshal([]byte(line), &sniff); err != nil {
		return nil, fmt.Errorf("protocol: decode: %w", err)
	}

	switch sniff.Type {
	case TypeJoinGame:
		return decodeAs[JoinGame](line)
	case TypeMove:
		return decodeAs[Move](line)
	case TypeWaiting:
		return decodeAs[Waiting](line)
	case TypeGameStart:
		return decodeAs[GameStart](line)
	case TypeBoardUpdate:
		return decodeAs[BoardUpdate](line)
	case TypeGameOver:
		return decodeAs[GameOver](line)
	case TypeOpponentLeft:
		return decodeAs[OpponentLeft](line)
	case TypeError:
		return decodeAs[Error](line)
	case TypeServerShutdown:
		return decodeAs[ServerShutdown](line)
	default:
		return nil, fmt.Errorf("protocol: decode: unknown message type %q", sniff.Type)
	}
}

func decodeAs[T any](line string) (any, error) {
	var m T
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		return nil, fmt.Errorf("protocol: decode: %w", err)
	}
	return m, nil
}

// Conn sends and receives protocol messages over a persistent net.Conn, one
// message per line. Used by both the server (per accepted connection) and
// the client (its single connection to the server).
type Conn struct {
	rwc    io.ReadWriteCloser
	r      *bufio.Reader
	sendMu sync.Mutex
}

// NewConn wraps an already-established connection.
func NewConn(rwc io.ReadWriteCloser) *Conn {
	return &Conn{rwc: rwc, r: bufio.NewReader(rwc)}
}

// Send encodes and writes msg. Safe for concurrent use: a room broadcast
// and a server-shutdown notification can both target the same Conn from
// different goroutines.
func (c *Conn) Send(msg any) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	return Encode(c.rwc, msg)
}

// Receive reads and decodes the next message.
func (c *Conn) Receive() (any, error) {
	return Decode(c.r)
}

// Close closes the underlying connection.
func (c *Conn) Close() error {
	return c.rwc.Close()
}
