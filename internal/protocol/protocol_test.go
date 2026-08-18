package protocol_test

import (
	"bufio"
	"bytes"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"

	"tictactoe/internal/protocol"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		msg  any
	}{
		{"join_game", protocol.JoinGame{Type: protocol.TypeJoinGame}},
		{"move", protocol.Move{Type: protocol.TypeMove, Row: 1, Col: 2}},
		{"waiting", protocol.Waiting{Type: protocol.TypeWaiting}},
		{"game_start", protocol.GameStart{
			Type: protocol.TypeGameStart, Symbol: "X", Opponent: "player-2", Turn: "X", Counter: 0,
		}},
		{"board_update", protocol.BoardUpdate{
			Type: protocol.TypeBoardUpdate,
			Board: [3][3]string{
				{"X", "", ""},
				{"", "O", ""},
				{"", "", ""},
			},
			Turn:    "O",
			Counter: 1,
		}},
		{"game_over", protocol.GameOver{
			Type:   protocol.TypeGameOver,
			Result: "win",
			Board: [3][3]string{
				{"X", "X", "X"},
				{"O", "O", ""},
				{"", "", ""},
			},
		}},
		{"opponent_left", protocol.OpponentLeft{Type: protocol.TypeOpponentLeft}},
		{"error", protocol.Error{Type: protocol.TypeError, Message: "cell occupied"}},
		{"server_shutdown", protocol.ServerShutdown{Type: protocol.TypeServerShutdown}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := protocol.Encode(&buf, tc.msg); err != nil {
				t.Fatalf("Encode: %v", err)
			}

			got, err := protocol.Decode(bufio.NewReader(&buf))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}

			if !reflect.DeepEqual(got, tc.msg) {
				t.Fatalf("got %#v, want %#v", got, tc.msg)
			}
		})
	}
}

func TestDecodeUnknownTypeReturnsError(t *testing.T) {
	r := bufio.NewReader(strings.NewReader(`{"type":"bogus"}` + "\n"))
	_, err := protocol.Decode(r)
	if err == nil {
		t.Fatal("expected error for unknown message type, got nil")
	}
}

func TestDecodeMalformedJSONReturnsError(t *testing.T) {
	r := bufio.NewReader(strings.NewReader(`{not json` + "\n"))
	_, err := protocol.Decode(r)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestDecodeTwoMessagesInSequenceOnSameStream(t *testing.T) {
	var buf bytes.Buffer
	first := protocol.Move{Type: protocol.TypeMove, Row: 0, Col: 0}
	second := protocol.Move{Type: protocol.TypeMove, Row: 1, Col: 1}

	if err := protocol.Encode(&buf, first); err != nil {
		t.Fatalf("Encode first: %v", err)
	}
	if err := protocol.Encode(&buf, second); err != nil {
		t.Fatalf("Encode second: %v", err)
	}

	r := bufio.NewReader(&buf)

	got1, err := protocol.Decode(r)
	if err != nil {
		t.Fatalf("Decode first: %v", err)
	}
	if !reflect.DeepEqual(got1, first) {
		t.Fatalf("first: got %#v, want %#v", got1, first)
	}

	got2, err := protocol.Decode(r)
	if err != nil {
		t.Fatalf("Decode second: %v", err)
	}
	if !reflect.DeepEqual(got2, second) {
		t.Fatalf("second: got %#v, want %#v", got2, second)
	}
}

func TestConnSendReceiveRoundTrip(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	serverDone := make(chan any, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		c := protocol.NewConn(conn)
		msg, err := c.Receive()
		if err != nil {
			serverDone <- err
			return
		}
		serverDone <- msg
	}()

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer clientConn.Close()

	c := protocol.NewConn(clientConn)
	sent := protocol.JoinGame{Type: protocol.TypeJoinGame}
	if err := c.Send(sent); err != nil {
		t.Fatalf("Send: %v", err)
	}

	got := <-serverDone
	if err, ok := got.(error); ok {
		t.Fatalf("server side: %v", err)
	}
	if !reflect.DeepEqual(got, sent) {
		t.Fatalf("got %#v, want %#v", got, sent)
	}
}

// TestConnSendIsSafeForConcurrentUse guards against the real scenario in
// serve(): a shutdown goroutine may Send to a Conn at the same moment a
// room broadcast (running on another player's goroutine) also Sends to it.
func TestConnSendIsSafeForConcurrentUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		for {
			if _, err := r.ReadString('\n'); err != nil {
				return
			}
		}
	}()

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer clientConn.Close()

	c := protocol.NewConn(clientConn)

	const n = 50
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Send(protocol.Waiting{Type: protocol.TypeWaiting})
		}()
	}
	wg.Wait()
}

func TestConnSendReceiveMultipleMessages(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		c := protocol.NewConn(conn)
		for i := 0; i < 3; i++ {
			msg, err := c.Receive()
			if err != nil {
				return
			}
			mv := msg.(protocol.Move)
			c.Send(protocol.BoardUpdate{Type: protocol.TypeBoardUpdate, Turn: "O", Counter: mv.Row})
		}
	}()

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer clientConn.Close()

	c := protocol.NewConn(clientConn)
	for i := 0; i < 3; i++ {
		if err := c.Send(protocol.Move{Type: protocol.TypeMove, Row: i, Col: i}); err != nil {
			t.Fatalf("Send %d: %v", i, err)
		}
		msg, err := c.Receive()
		if err != nil {
			t.Fatalf("Receive %d: %v", i, err)
		}
		bu := msg.(protocol.BoardUpdate)
		if bu.Counter != i {
			t.Fatalf("round %d: got counter %d, want %d", i, bu.Counter, i)
		}
	}
}
