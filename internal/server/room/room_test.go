package room_test

import (
	"sync"
	"testing"

	"tictactoe/internal/protocol"
	"tictactoe/internal/server/room"
)

// fakeSender records every message sent to it, standing in for a real
// *protocol.Conn so Room can be tested without opening sockets.
type fakeSender struct {
	mu   sync.Mutex
	sent []any
}

func (f *fakeSender) Send(msg any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, msg)
	return nil
}

func (f *fakeSender) all() []any {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]any, len(f.sent))
	copy(out, f.sent)
	return out
}

func (f *fakeSender) last() any {
	all := f.all()
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

func countBoardUpdates(msgs []any) int {
	n := 0
	for _, m := range msgs {
		if _, ok := m.(protocol.BoardUpdate); ok {
			n++
		}
	}
	return n
}

func TestNewSendsGameStartToBothPlayersWithOppositeSymbols(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}

	room.New(a, b)

	aStart, ok := a.last().(protocol.GameStart)
	if !ok {
		t.Fatalf("a's last message is %#v, want GameStart", a.last())
	}
	bStart, ok := b.last().(protocol.GameStart)
	if !ok {
		t.Fatalf("b's last message is %#v, want GameStart", b.last())
	}

	if aStart.Symbol != "X" || bStart.Symbol != "O" {
		t.Fatalf("got symbols a=%q b=%q, want a=X b=O", aStart.Symbol, bStart.Symbol)
	}
	if aStart.Turn != "X" || bStart.Turn != "X" {
		t.Fatalf("got turns a=%q b=%q, want both X (X moves first)", aStart.Turn, bStart.Turn)
	}
}

func TestApplyMoveBroadcastsBoardUpdateToBothPlayers(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	if err := r.ApplyMove(a, 0, 0); err != nil {
		t.Fatalf("ApplyMove: %v", err)
	}

	aUpdate, ok := a.last().(protocol.BoardUpdate)
	if !ok {
		t.Fatalf("a's last message is %#v, want BoardUpdate", a.last())
	}
	bUpdate, ok := b.last().(protocol.BoardUpdate)
	if !ok {
		t.Fatalf("b's last message is %#v, want BoardUpdate", b.last())
	}

	if aUpdate.Board[0][0] != "X" || bUpdate.Board[0][0] != "X" {
		t.Fatalf("board[0][0] = %q/%q, want X/X", aUpdate.Board[0][0], bUpdate.Board[0][0])
	}
	if aUpdate.Counter != 1 || bUpdate.Counter != 1 {
		t.Fatalf("counter = %d/%d, want 1/1", aUpdate.Counter, bUpdate.Counter)
	}
	if aUpdate.Turn != "O" || bUpdate.Turn != "O" {
		t.Fatalf("turn = %q/%q, want O/O", aUpdate.Turn, bUpdate.Turn)
	}
}

func TestApplyMoveOutOfTurnSendsErrorToSenderOnly(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	if err := r.ApplyMove(b, 0, 0); err != nil {
		t.Fatalf("ApplyMove: %v", err)
	}

	if _, ok := b.last().(protocol.Error); !ok {
		t.Fatalf("b's last message is %#v, want Error", b.last())
	}
	if _, ok := a.last().(protocol.GameStart); !ok {
		t.Fatalf("a should not have received anything beyond game_start, got %#v", a.last())
	}
}

func TestApplyMoveOnOccupiedCellSendsErrorToSenderOnly(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	if err := r.ApplyMove(a, 0, 0); err != nil {
		t.Fatalf("first ApplyMove: %v", err)
	}
	if err := r.ApplyMove(b, 0, 0); err != nil {
		t.Fatalf("second ApplyMove: %v", err)
	}

	errMsg, ok := b.last().(protocol.Error)
	if !ok {
		t.Fatalf("b's last message is %#v, want Error", b.last())
	}
	if errMsg.Message == "" {
		t.Fatal("expected a non-empty error message")
	}
}

func TestApplyMoveAlternatesTurns(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	if err := r.ApplyMove(a, 0, 0); err != nil {
		t.Fatalf("a's move: %v", err)
	}
	if err := r.ApplyMove(b, 1, 1); err != nil {
		t.Fatalf("b's move: %v", err)
	}

	update, ok := a.last().(protocol.BoardUpdate)
	if !ok {
		t.Fatalf("a's last message is %#v, want BoardUpdate", a.last())
	}
	if update.Board[1][1] != "O" {
		t.Fatalf("board[1][1] = %q, want O", update.Board[1][1])
	}
	if update.Counter != 2 {
		t.Fatalf("counter = %d, want 2", update.Counter)
	}
}

func TestLeaveNotifiesOnlyTheOtherPlayer(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	r.Leave(a)

	if _, ok := b.last().(protocol.OpponentLeft); !ok {
		t.Fatalf("b's last message is %#v, want OpponentLeft", b.last())
	}
	if _, ok := a.last().(protocol.OpponentLeft); ok {
		t.Fatal("a (who left) should not receive opponent_left")
	}
}

func TestApplyMoveAfterLeaveIsRejected(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	r.Leave(a)

	if err := r.ApplyMove(b, 0, 0); err != nil {
		t.Fatalf("ApplyMove: %v", err)
	}
	if _, ok := b.last().(protocol.Error); !ok {
		t.Fatalf("b's last message is %#v, want Error", b.last())
	}
}

func TestApplyMoveThatWinsSendsGameOverInsteadOfBoardUpdate(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	// X wins the top row: a plays (0,0),(0,1),(0,2); b plays (1,0),(1,1).
	moves := []struct {
		sender   *fakeSender
		row, col int
	}{
		{a, 0, 0},
		{b, 1, 0},
		{a, 0, 1},
		{b, 1, 1},
		{a, 0, 2}, // completes the top row for X
	}
	for _, m := range moves {
		if err := r.ApplyMove(m.sender, m.row, m.col); err != nil {
			t.Fatalf("ApplyMove(%d,%d): %v", m.row, m.col, err)
		}
	}

	aOver, ok := a.last().(protocol.GameOver)
	if !ok {
		t.Fatalf("a's last message is %#v, want GameOver", a.last())
	}
	bOver, ok := b.last().(protocol.GameOver)
	if !ok {
		t.Fatalf("b's last message is %#v, want GameOver", b.last())
	}

	if aOver.Result != "win" {
		t.Fatalf("a's result = %q, want win", aOver.Result)
	}
	if bOver.Result != "lose" {
		t.Fatalf("b's result = %q, want lose", bOver.Result)
	}

	wantBoard := [3][3]string{
		{"X", "X", "X"},
		{"O", "O", ""},
		{"", "", ""},
	}
	if aOver.Board != wantBoard {
		t.Fatalf("a's board = %v, want %v", aOver.Board, wantBoard)
	}
	if bOver.Board != wantBoard {
		t.Fatalf("b's board = %v, want %v", bOver.Board, wantBoard)
	}

	// 4 non-winning moves happened before the 5th, winning one -- that 5th
	// move must have sent game_over instead of a board_update, not both.
	if got := countBoardUpdates(a.all()); got != 4 {
		t.Fatalf("a received %d board_update messages, want 4 (none for the winning move)", got)
	}
	if got := countBoardUpdates(b.all()); got != 4 {
		t.Fatalf("b received %d board_update messages, want 4 (none for the winning move)", got)
	}
}

func TestApplyMoveThatDrawsSendsGameOverWithDrawResult(t *testing.T) {
	a := &fakeSender{}
	b := &fakeSender{}
	r := room.New(a, b)

	// Fills the board with no winner:
	//   X O X
	//   X O O
	//   O X X
	moves := []struct {
		sender   *fakeSender
		row, col int
	}{
		{a, 0, 0}, {b, 0, 1},
		{a, 1, 0}, {b, 1, 1},
		{a, 0, 2}, {b, 1, 2},
		{a, 2, 1}, {b, 2, 0},
		{a, 2, 2},
	}
	for _, m := range moves {
		if err := r.ApplyMove(m.sender, m.row, m.col); err != nil {
			t.Fatalf("ApplyMove(%d,%d): %v", m.row, m.col, err)
		}
	}

	aOver, ok := a.last().(protocol.GameOver)
	if !ok {
		t.Fatalf("a's last message is %#v, want GameOver", a.last())
	}
	bOver, ok := b.last().(protocol.GameOver)
	if !ok {
		t.Fatalf("b's last message is %#v, want GameOver", b.last())
	}

	if aOver.Result != "draw" || bOver.Result != "draw" {
		t.Fatalf("results = %q/%q, want draw/draw", aOver.Result, bOver.Result)
	}

	// 8 non-ending moves happened before the 9th, board-filling one -- that
	// 9th move must have sent game_over instead of a board_update.
	if got := countBoardUpdates(a.all()); got != 8 {
		t.Fatalf("a received %d board_update messages, want 8 (none for the drawing move)", got)
	}
	if got := countBoardUpdates(b.all()); got != 8 {
		t.Fatalf("b received %d board_update messages, want 8 (none for the drawing move)", got)
	}
}
