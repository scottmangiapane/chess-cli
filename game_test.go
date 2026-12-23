package main

import (
	"strings"
	"testing"
)

func playMoves(t *testing.T, stockfish *Stockfish, moves string) Game {
	t.Helper()
	game := newGame("w")
	for _, move := range strings.Fields(moves) {
		if game.Result != "*" {
			t.Fatalf("game ended (%s) before %s", game.Result, move)
		}
		if err := playPGNMove(stockfish, &game, move); err != nil {
			t.Fatal(err)
		}
		if _, err := game.updateResult(stockfish); err != nil {
			t.Fatal(err)
		}
	}
	return game
}

func TestUndo(t *testing.T) {
	const white, black = "8/8/8/8/8/8/8/8 w - - 0 1", "8/8/8/8/8/8/8/8 b - - 0 1"
	history := []Move{{Before: white, After: black}, {Before: black, After: white}, {Before: white, After: black}}
	tests := []struct {
		plies     int
		color     string
		wantPlies int
		wantOK    bool
	}{
		{0, "w", 0, false},
		{1, "w", 0, true},
		{2, "w", 0, true},
		{0, "b", 0, false},
		{1, "b", 1, false}, // Only Stockfish has moved.
		{2, "b", 1, true},
		{3, "b", 1, true},
	}
	for _, test := range tests {
		game := Game{FEN: white, History: history[:test.plies], PlayerColor: test.color}
		if test.plies > 0 {
			game.FEN = history[test.plies-1].After
		}
		ok := game.undo()
		if ok != test.wantOK || len(game.History) != test.wantPlies || ok && sideToMove(game.FEN) != test.color {
			t.Errorf("%d plies as %s: got %v, %+v", test.plies, test.color, ok, game)
		}
	}
}

func TestInsufficientMaterial(t *testing.T) {
	tests := map[string]bool{
		"4k3/8/8/8/8/8/8/4K3":    true,
		"4k3/8/8/8/8/8/8/4KN2":   true,
		"4kb2/8/8/8/8/8/8/4K3":   true,
		"4kb2/8/8/8/8/8/8/2B1K3": true,  // Same square color.
		"4kb2/8/8/8/8/8/8/4KB2":  false, // Opposite square colors.
		"4kn2/8/8/8/8/8/8/4KN2":  false,
		"4k3/8/8/8/8/8/8/4KBN1":  false,
		"4k3/8/8/8/8/8/4P3/4K3":  false,
		"4k3/8/8/8/8/8/8/4K2R":   false,
	}
	for board, want := range tests {
		if got := insufficientMaterial(board + " w - - 0 1"); got != want {
			t.Errorf("%s: got %v, want %v", board, got, want)
		}
	}
}

func TestFiftyMoveRule(t *testing.T) {
	const board = "4k3/8/8/8/8/8/8/4K2R w - - "
	if got := (&Game{FEN: board + "99 80"}).drawNotice(); got != "" {
		t.Errorf("99 half-moves: got %q", got)
	}
	if got := (&Game{FEN: board + "100 80"}).drawNotice(); !strings.Contains(got, "fifty-move") {
		t.Errorf("100 half-moves: got %q", got)
	}
}

func TestThreefoldRepetition(t *testing.T) {
	stockfish := startTestEngine(t)
	const shuffle = "g1f3 g8f6 f3g1 f6g8 "
	if game := playMoves(t, stockfish, shuffle); game.Result != "*" {
		t.Errorf("second occurrence: got %s", game.Result)
	}
	if game := playMoves(t, stockfish, shuffle+shuffle); game.Result != "1/2-1/2" {
		t.Errorf("third occurrence: got %s", game.Result)
	}
}

func TestUpdateResult(t *testing.T) {
	stockfish := startTestEngine(t)
	tests := []struct{ name, fen, want string }{
		{"in progress", InitialFEN, "*"},
		{"white mates", "R3k3/8/4K3/8/8/8/8/8 b - - 0 1", "1-0"},
		{"black mates", "r3K3/8/4k3/8/8/8/8/8 w - - 0 1", "0-1"},
		{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", "1/2-1/2"},
		{"mate on the fiftieth move", "R3k3/8/4K3/8/8/8/8/8 b - - 100 90", "1-0"},
	}
	for _, test := range tests {
		game := Game{FEN: test.fen}
		if _, err := game.updateResult(stockfish); err != nil || game.Result != test.want {
			t.Errorf("%s: got %q, %v; want %q", test.name, game.Result, err, test.want)
		}
	}
}

func TestPlayAddsCheckSuffix(t *testing.T) {
	stockfish := startTestEngine(t)
	tests := []struct{ fen, uci, san, want string }{
		{"4k3/8/8/8/8/8/8/R3K3 w - - 0 1", "a1a7", "Ra7", "Ra7"},
		{"4k3/8/8/8/8/8/8/R3K3 w - - 0 1", "a1a8", "Ra8", "Ra8+"},
		{"4k3/8/4K3/8/8/8/8/R7 w - - 0 1", "a1a8", "Ra8", "Ra8#"},
	}
	for _, test := range tests {
		game := Game{FEN: test.fen}
		if err := game.play(stockfish, test.uci, test.san); err != nil {
			t.Fatal(err)
		}
		if got := game.History[0].SAN; got != test.want {
			t.Errorf("got %s, want %s", got, test.want)
		}
	}
}
