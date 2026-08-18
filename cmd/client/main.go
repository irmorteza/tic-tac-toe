package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"tictactoe/internal/client"
	"tictactoe/internal/protocol"
)

func main() {
	addr := flag.String("addr", "localhost:7000", "server address")
	flag.Parse()

	stdin := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("1. Join game")
		fmt.Println("2. Exit")
		fmt.Print("> ")

		if !stdin.Scan() {
			return
		}

		switch strings.TrimSpace(stdin.Text()) {
		case "1":
			playGame(*addr, stdin)
		case "2":
			return
		default:
			fmt.Println("please enter 1 or 2")
		}
	}
}

// playGame connects to addr, joins the FIFO queue, and drives one game to
// completion. The game is turn-based, so it's safe to alternate blocking
// reads from the server with blocking reads from stdin on a single
// goroutine -- there's never a reason to read stdin while waiting on the
// opponent.
func playGame(addr string, stdin *bufio.Scanner) {
	conn, err := client.Dial(addr)
	if err != nil {
		fmt.Printf("could not connect to %s: %v\n", addr, err)
		return
	}
	defer conn.Close()

	if err := conn.Send(protocol.JoinGame{Type: protocol.TypeJoinGame}); err != nil {
		fmt.Printf("send join_game: %v\n", err)
		return
	}

	var mySymbol, turn string

	for {
		msg, err := conn.Receive()
		if err != nil {
			fmt.Println("disconnected from server")
			return
		}

		switch m := msg.(type) {
		case protocol.Waiting:
			fmt.Println("waiting for an opponent...")

		case protocol.GameStart:
			mySymbol, turn = m.Symbol, m.Turn
			fmt.Printf("game started! you are %s, opponent is %s\n", m.Symbol, m.Opponent)
			fmt.Print(renderBoard([3][3]string{}))
			if turn == mySymbol {
				promptMove(conn, stdin)
			} else {
				fmt.Println("waiting for opponent's move...")
			}

		case protocol.BoardUpdate:
			turn = m.Turn
			fmt.Print(renderBoard(m.Board))
			if turn == mySymbol {
				promptMove(conn, stdin)
			} else {
				fmt.Println("waiting for opponent's move...")
			}

		case protocol.Error:
			fmt.Printf("error: %s\n", m.Message)
			if turn == mySymbol {
				promptMove(conn, stdin)
			}

		case protocol.GameOver:
			fmt.Print(renderBoard(m.Board))
			fmt.Printf("game over: %s\n", m.Result)
			return

		case protocol.OpponentLeft:
			fmt.Println("opponent left the game")
			return

		case protocol.ServerShutdown:
			fmt.Println("server is shutting down")
			return
		}
	}
}

// promptMove reads row/col from stdin and sends it as a move, reprompting
// on unparseable input.
func promptMove(conn *protocol.Conn, stdin *bufio.Scanner) {
	for {
		fmt.Print("your move (row col, 1-3): ")
		if !stdin.Scan() {
			return
		}

		row, col, err := parseMove(stdin.Text())
		if err != nil {
			fmt.Println(err)
			continue
		}

		if err := conn.Send(protocol.Move{Type: protocol.TypeMove, Row: row, Col: col}); err != nil {
			fmt.Println("send move:", err)
		}
		return
	}
}
