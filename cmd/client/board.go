package main

import (
	"fmt"
	"strings"
)

// renderBoard formats a 3x3 board as a simple text grid, using "." for
// empty cells.
func renderBoard(board [3][3]string) string {
	var b strings.Builder
	for r := 0; r < 3; r++ {
		cells := make([]string, 3)
		for c := 0; c < 3; c++ {
			cell := board[r][c]
			if cell == "" {
				cell = "."
			}
			cells[c] = cell
		}
		fmt.Fprintln(&b, strings.Join(cells, " | "))
		if r < 2 {
			fmt.Fprintln(&b, "---------")
		}
	}
	return b.String()
}
