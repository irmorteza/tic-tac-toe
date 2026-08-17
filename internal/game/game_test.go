package game_test

import (
	"testing"

	"tictactoe/internal/game"
)

func TestApplyMovePlacesMarkOnEmptyCell(t *testing.T) {
	var b game.Board

	got, err := game.ApplyMove(b, 1, 1, game.MarkX)
	if err != nil {
		t.Fatalf("ApplyMove: %v", err)
	}
	if got[1][1] != game.MarkX {
		t.Fatalf("got %q at [1][1], want %q", got[1][1], game.MarkX)
	}
}

func TestApplyMoveLeavesOtherCellsUnchanged(t *testing.T) {
	var b game.Board

	got, err := game.ApplyMove(b, 0, 0, game.MarkX)
	if err != nil {
		t.Fatalf("ApplyMove: %v", err)
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if r == 0 && c == 0 {
				continue
			}
			if got[r][c] != "" {
				t.Fatalf("cell [%d][%d] = %q, want empty", r, c, got[r][c])
			}
		}
	}
}

func TestApplyMoveRejectsOccupiedCell(t *testing.T) {
	var b game.Board
	b, err := game.ApplyMove(b, 0, 0, game.MarkX)
	if err != nil {
		t.Fatalf("first ApplyMove: %v", err)
	}

	_, err = game.ApplyMove(b, 0, 0, game.MarkO)
	if err == nil {
		t.Fatal("expected error placing on an occupied cell, got nil")
	}
}

func TestApplyMoveRejectsOutOfBoundsCoordinates(t *testing.T) {
	var b game.Board

	cases := []struct{ row, col int }{
		{-1, 0}, {0, -1}, {3, 0}, {0, 3}, {5, 5},
	}
	for _, tc := range cases {
		_, err := game.ApplyMove(b, tc.row, tc.col, game.MarkX)
		if err == nil {
			t.Fatalf("row=%d col=%d: expected error, got nil", tc.row, tc.col)
		}
	}
}

func TestCheckWinner(t *testing.T) {
	cases := []struct {
		name       string
		board      game.Board
		wantWinner string
		wantDone   bool
	}{
		{
			name: "row 0 win",
			board: game.Board{
				{game.MarkX, game.MarkX, game.MarkX},
				{game.MarkO, game.MarkO, ""},
				{"", "", ""},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "row 1 win",
			board: game.Board{
				{"", "", ""},
				{game.MarkO, game.MarkO, game.MarkO},
				{game.MarkX, game.MarkX, ""},
			},
			wantWinner: game.MarkO,
			wantDone:   true,
		},
		{
			name: "row 2 win",
			board: game.Board{
				{game.MarkO, game.MarkO, ""},
				{"", "", ""},
				{game.MarkX, game.MarkX, game.MarkX},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "column 0 win",
			board: game.Board{
				{game.MarkX, game.MarkO, ""},
				{game.MarkX, game.MarkO, ""},
				{game.MarkX, "", ""},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "column 1 win",
			board: game.Board{
				{game.MarkO, game.MarkX, ""},
				{game.MarkO, game.MarkX, ""},
				{"", game.MarkX, ""},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "column 2 win",
			board: game.Board{
				{"", "", game.MarkX},
				{game.MarkO, "", game.MarkX},
				{game.MarkO, "", game.MarkX},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "diagonal win",
			board: game.Board{
				{game.MarkX, game.MarkO, ""},
				{game.MarkO, game.MarkX, ""},
				{"", "", game.MarkX},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "anti-diagonal win",
			board: game.Board{
				{"", game.MarkO, game.MarkX},
				{game.MarkO, game.MarkX, ""},
				{game.MarkX, "", ""},
			},
			wantWinner: game.MarkX,
			wantDone:   true,
		},
		{
			name: "full board draw",
			board: game.Board{
				{game.MarkX, game.MarkO, game.MarkX},
				{game.MarkX, game.MarkO, game.MarkO},
				{game.MarkO, game.MarkX, game.MarkX},
			},
			wantWinner: "",
			wantDone:   true,
		},
		{
			name: "partial board, no winner yet",
			board: game.Board{
				{game.MarkX, game.MarkO, ""},
				{"", game.MarkX, ""},
				{"", "", game.MarkO},
			},
			wantWinner: "",
			wantDone:   false,
		},
		{
			name:       "empty board",
			board:      game.Board{},
			wantWinner: "",
			wantDone:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			winner, done := game.CheckWinner(tc.board)
			if winner != tc.wantWinner || done != tc.wantDone {
				t.Fatalf("got winner=%q done=%v, want winner=%q done=%v", winner, done, tc.wantWinner, tc.wantDone)
			}
		})
	}
}
