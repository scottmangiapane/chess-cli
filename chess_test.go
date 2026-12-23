package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func startTestEngine(t *testing.T) *Stockfish {
	t.Helper()
	if _, err := exec.LookPath(DefaultStockfishName); err != nil {
		t.Skip("stockfish is not on PATH")
	}
	stockfish, err := StartStockfish(DefaultStockfishName, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stockfish.Close)
	return stockfish
}

func TestSANBase(t *testing.T) {
	tests := []struct {
		name, fen, move string
		legal           []string
		want            string
	}{
		{"pawn", InitialFEN, "e2e4", nil, "e4"},
		{"knight", InitialFEN, "g1f3", nil, "Nf3"},
		{"castle short", "4k3/8/8/8/8/8/8/4K2R w K - 0 1", "e1g1", nil, "O-O"},
		{"castle long", "r3k3/8/8/8/8/8/8/4K3 b q - 0 1", "e8c8", nil, "O-O-O"},
		{"en passant", "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2", "e5d6", nil, "exd6"},
		{"capture promotion", "3rk3/4P3/8/8/8/8/8/4K3 w - - 0 1", "e7d8q", nil, "exd8=Q"},
		{"by file", "4k3/8/8/8/8/8/4K3/R6R w - - 0 1", "a1d1", []string{"a1d1", "h1d1"}, "Rad1"},
		{"by rank", "4k3/8/8/R7/8/8/4K3/R7 w - - 0 1", "a1a3", []string{"a1a3", "a5a3"}, "R1a3"},
		{"by square", "4k3/8/8/8/Q6Q/8/4K3/Q7 w - - 0 1", "a4d4", []string{"a4d4", "h4d4", "a1d4"}, "Qa4d4"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SANBase(test.fen, test.move, test.legal); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveMove(t *testing.T) {
	legal := []string{"e2e4", "g1f3", "b1c3"}
	for _, input := range []string{"g1f3", "G1F3", "Nf3", "Nf3+", "Nf3!?"} {
		if uci, san, err := ResolveMove(InitialFEN, input, legal); err != nil || uci != "g1f3" || san != "Nf3" {
			t.Errorf("%q: got %q, %q, %v", input, uci, san, err)
		}
	}
	// Notation is deliberately strict about case.
	for _, input := range []string{"nf3", "E4", "e5", "e2e5", ""} {
		if uci, _, err := ResolveMove(InitialFEN, input, legal); err == nil {
			t.Errorf("%q: resolved to %q, want an error", input, uci)
		}
	}
}

func TestTokenizePGNMovetext(t *testing.T) {
	got, err := tokenizePGNMovetext("1.e4 {king's pawn} e5 (1... c5 (1... e6)) 2. Nf3 ; rest\n2... Nc6 ! 1-0")
	want := []string{"e4", "e5", "Nf3", "Nc6", "1-0"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	for _, input := range []string{"e4 {", "e4 (", "e4 )"} {
		if _, err := tokenizePGNMovetext(input); err == nil {
			t.Errorf("%q: want an error", input)
		}
	}
}

func TestUndo(t *testing.T) {
	history := []Move{{Before: "p0"}, {Before: "p1"}, {Before: "p2"}}
	tests := []struct {
		plies   int
		color   string
		wantLen int
		wantFEN string
		wantOK  bool
	}{
		{0, "w", 0, "now", false},
		{1, "w", 0, "p0", true},
		{2, "w", 0, "p0", true},
		{1, "b", 1, "now", false}, // Only Stockfish has moved.
		{2, "b", 1, "p1", true},
		{3, "b", 1, "p1", true},
	}
	for _, test := range tests {
		got, fen, ok := Undo(history[:test.plies], "now", test.color)
		if len(got) != test.wantLen || fen != test.wantFEN || ok != test.wantOK {
			t.Errorf("%d plies as %s: got %d, %q, %v", test.plies, test.color, len(got), fen, ok)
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
	if got := drawNotice(nil, board+"99 80"); got != "" {
		t.Errorf("99 half-moves: got %q", got)
	}
	if got := drawNotice(nil, board+"100 80"); !strings.Contains(got, "fifty-move") {
		t.Errorf("100 half-moves: got %q", got)
	}
}

func TestCheckmateBeatsFiftyMoveRule(t *testing.T) {
	stockfish := startTestEngine(t)
	result, _, err := GameStatus(stockfish, nil, "R3k3/8/4K3/8/8/8/8/8 b - - 100 90")
	if err != nil || result != "1-0" {
		t.Errorf("got %q, %v; want 1-0", result, err)
	}
}

// playMoves plays UCI moves from the starting position, returning the state
// after the last one.
func playMoves(t *testing.T, stockfish *Stockfish, moves string) (string, []Move, string) {
	t.Helper()
	fen, result := InitialFEN, "*"
	var history []Move
	for _, uci := range strings.Fields(moves) {
		if result != "*" {
			t.Fatalf("game ended (%s) before %s", result, uci)
		}
		legal, err := stockfish.LegalMoves(fen)
		if err != nil {
			t.Fatal(err)
		}
		_, san, err := ResolveMove(fen, uci, legal)
		if err != nil {
			t.Fatal(err)
		}
		if fen, history, result, _, err = applyMove(stockfish, fen, history, uci, san); err != nil {
			t.Fatal(err)
		}
	}
	return fen, history, result
}

func TestThreefoldRepetition(t *testing.T) {
	stockfish := startTestEngine(t)
	const shuffle = "g1f3 g8f6 f3g1 f6g8 "
	if _, _, result := playMoves(t, stockfish, shuffle); result != "*" {
		t.Errorf("second occurrence: got %s", result)
	}
	if _, _, result := playMoves(t, stockfish, shuffle+shuffle); result != "1/2-1/2" {
		t.Errorf("third occurrence: got %s", result)
	}
}

func TestBestMoveSearchesPositionFromHistory(t *testing.T) {
	stockfish := startTestEngine(t)
	_, history, _ := playMoves(t, stockfish, "f2f3 e7e5 g2g4")
	if best, err := stockfish.BestMove(history, 5, MaxSkill); err != nil || best != "d8h4" {
		t.Errorf("got %q, %v; want the mate d8h4", best, err)
	}
}

func TestPGNRoundTrip(t *testing.T) {
	stockfish := startTestEngine(t)
	fen, history, result := playMoves(t, stockfish, "f2f3 e7e5 g2g4 d8h4")
	path := filepath.Join(t.TempDir(), "my game.pgn")
	if err := SavePGN(path, history, result, "b"); err != nil {
		t.Fatal(err)
	}
	gotFEN, gotHistory, gotResult, color, err := LoadPGN(stockfish, path, "w")
	if err != nil {
		t.Fatal(err)
	}
	if gotFEN != fen || !reflect.DeepEqual(gotHistory, history) || gotResult != "0-1" || color != "b" {
		t.Errorf("got %q, %v, %s, %s", gotFEN, gotHistory, gotResult, color)
	}
}

func TestLoadPGNReadsOnlyFirstGame(t *testing.T) {
	stockfish := startTestEngine(t)
	path := filepath.Join(t.TempDir(), "two.pgn")
	games := "[White \"Player\"]\n\n1. e4 e5 1-0\n\n[Black \"Player\"]\n\n1. d4 0-1\n"
	if err := os.WriteFile(path, []byte(games), 0644); err != nil {
		t.Fatal(err)
	}
	_, history, result, color, err := LoadPGN(stockfish, path, "w")
	if err != nil || len(history) != 2 || result != "1-0" || color != "w" {
		t.Errorf("got %d moves, %s, %s, %v", len(history), result, color, err)
	}
}
