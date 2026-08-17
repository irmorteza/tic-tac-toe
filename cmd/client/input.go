package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseMove parses "row col" (e.g. "1 2") as 1-indexed coordinates, the
// way they're shown to the user, and returns them converted to the
// zero-indexed coordinates the protocol and board logic use.
func parseMove(line string) (row, col int, err error) {
	fields := strings.Fields(line)
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("expected two numbers 'row col', got %q", line)
	}

	row, err = strconv.Atoi(fields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid row %q: %w", fields[0], err)
	}
	col, err = strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid col %q: %w", fields[1], err)
	}

	if row < 1 || row > 3 || col < 1 || col > 3 {
		return 0, 0, fmt.Errorf("row and col must each be between 1 and 3, got %d %d", row, col)
	}

	return row - 1, col - 1, nil
}
