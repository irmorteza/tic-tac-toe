package main

import "testing"

func TestParseMoveConvertsOneIndexedInputToZeroIndexed(t *testing.T) {
	row, col, err := parseMove("1 2")
	if err != nil {
		t.Fatalf("parseMove: %v", err)
	}
	if row != 0 || col != 1 {
		t.Fatalf("got row=%d col=%d, want row=0 col=1 (1-indexed \"1 2\" minus one)", row, col)
	}
}

func TestParseMoveTrimsExtraWhitespace(t *testing.T) {
	row, col, err := parseMove("  1   3  ")
	if err != nil {
		t.Fatalf("parseMove: %v", err)
	}
	if row != 0 || col != 2 {
		t.Fatalf("got row=%d col=%d, want row=0 col=2", row, col)
	}
}

func TestParseMoveRejectsWrongFieldCount(t *testing.T) {
	cases := []string{"", "1", "1 2 3"}
	for _, in := range cases {
		if _, _, err := parseMove(in); err == nil {
			t.Fatalf("parseMove(%q): expected error, got nil", in)
		}
	}
}

func TestParseMoveRejectsNonNumericInput(t *testing.T) {
	if _, _, err := parseMove("a b"); err == nil {
		t.Fatal("expected error for non-numeric input, got nil")
	}
}

func TestParseMoveRejectsOutOfRangeCoordinates(t *testing.T) {
	cases := []string{"0 1", "1 0", "4 1", "1 4", "0 0"}
	for _, in := range cases {
		if _, _, err := parseMove(in); err == nil {
			t.Fatalf("parseMove(%q): expected error for out-of-range 1-3 input, got nil", in)
		}
	}
}
