package main

import "testing"

func TestRenderBoardShowsDotsForEmptyCells(t *testing.T) {
	var board [3][3]string

	got := renderBoard(board)

	want := "" +
		". | . | .\n" +
		"---------\n" +
		". | . | .\n" +
		"---------\n" +
		". | . | .\n"

	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderBoardShowsPlacedMarks(t *testing.T) {
	board := [3][3]string{
		{"X", "", ""},
		{"", "O", ""},
		{"", "", "X"},
	}

	got := renderBoard(board)

	want := "" +
		"X | . | .\n" +
		"---------\n" +
		". | O | .\n" +
		"---------\n" +
		". | . | X\n"

	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
