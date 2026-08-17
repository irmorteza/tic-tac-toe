package lobby_test

import (
	"testing"

	"tictactoe/internal/server/lobby"
	"tictactoe/internal/server/room"
)

type fakeSender struct{}

func (fakeSender) Send(msg any) error { return nil }

func TestJoinAloneDoesNotPairYet(t *testing.T) {
	l := &lobby.Lobby{}

	ch := l.Join(fakeSender{})

	select {
	case r := <-ch:
		t.Fatalf("expected no room yet, got %v", r)
	default:
	}
}

func TestJoinSecondPlayerPairsBothWithTheSameRoom(t *testing.T) {
	l := &lobby.Lobby{}

	chA := l.Join(fakeSender{})
	chB := l.Join(fakeSender{})

	var roomA, roomB *room.Room
	select {
	case roomA = <-chA:
	default:
		t.Fatal("expected first player's channel to have a room by now")
	}
	select {
	case roomB = <-chB:
	default:
		t.Fatal("expected second player's channel to have a room by now")
	}

	if roomA == nil || roomB == nil {
		t.Fatal("expected non-nil rooms")
	}
	if roomA != roomB {
		t.Fatal("expected both players paired into the same room")
	}
}

func TestThirdPlayerWaitsAgainAfterFirstPairFills(t *testing.T) {
	l := &lobby.Lobby{}

	l.Join(fakeSender{}) // A
	l.Join(fakeSender{}) // B, pairs with A

	chC := l.Join(fakeSender{})
	select {
	case r := <-chC:
		t.Fatalf("expected C to be waiting alone, got room %v", r)
	default:
	}

	chD := l.Join(fakeSender{})
	select {
	case <-chC:
	default:
		t.Fatal("expected C to be paired once D joined")
	}
	select {
	case <-chD:
	default:
		t.Fatal("expected D to be paired immediately")
	}
}
