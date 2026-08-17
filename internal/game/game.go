// Package game holds the tic-tac-toe board and rules, independent of any
// networking. ApplyMove is real; CheckWinner is currently a stub (see its
// doc comment) so higher layers can be built and wired up before the win
// detection algorithm exists.
package game

import "fmt"

// Board is a 3x3 grid of cells; an empty string means unoccupied.
type Board [3][3]string

const (
	MarkX = "X"
	MarkO = "O"
)

// ApplyMove returns a copy of b with mark placed at (row, col). It returns
// an error if the coordinates are out of bounds or the cell is occupied;
// b is never mutated.
func ApplyMove(b Board, row, col int, mark string) (Board, error) {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return b, fmt.Errorf("game: move (%d,%d) is out of bounds", row+1, col+1)
	}
	if b[row][col] != "" {
		return b, fmt.Errorf("game: cell (%d,%d) is already occupied", row+1, col+1)
	}

	b[row][col] = mark
	return b, nil
}

// winningLines lists the 8 index triples that make a win: 3 rows, 3
// columns, and both diagonals.
var winningLines = [8][3][2]int{
	{{0, 0}, {0, 1}, {0, 2}}, // row 0
	{{1, 0}, {1, 1}, {1, 2}}, // row 1
	{{2, 0}, {2, 1}, {2, 2}}, // row 2
	{{0, 0}, {1, 0}, {2, 0}}, // col 0
	{{0, 1}, {1, 1}, {2, 1}}, // col 1
	{{0, 2}, {1, 2}, {2, 2}}, // col 2
	{{0, 0}, {1, 1}, {2, 2}}, // diagonal
	{{0, 2}, {1, 1}, {2, 0}}, // anti-diagonal
}

// CheckWinner reports whether the game has ended and who won, if anyone.
// done is true on either a win (winner is "X" or "O") or a full-board draw
// (winner is ""); done is false while the board still has empty cells and
// no line has been completed.
func CheckWinner(b Board) (winner string, done bool) {
	for _, line := range winningLines {
		a := b[line[0][0]][line[0][1]]
		c := b[line[1][0]][line[1][1]]
		d := b[line[2][0]][line[2][1]]
		if a != "" && a == c && c == d {
			return a, true
		}
	}

	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if b[r][c] == "" {
				return "", false
			}
		}
	}

	return "", true
}
