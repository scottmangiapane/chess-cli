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
	stockfish, err := startStockfish(DefaultStockfishName, 1, 16)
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
			if got := sanBase(test.fen, test.move, test.legal); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveMove(t *testing.T) {
	legal := []string{"e2e4", "g1f3", "b1c3"}
	for _, input := range []string{"g1f3", "G1F3", "Nf3", "Nf3+", "Nf3!?"} {
		if uci, san, err := resolveMove(InitialFEN, input, legal); err != nil || uci != "g1f3" || san != "Nf3" {
			t.Errorf("%q: got %q, %q, %v", input, uci, san, err)
		}
	}
	// Notation is deliberately strict about case.
	for _, input := range []string{"nf3", "E4", "e5", "e2e5", ""} {
		if uci, _, err := resolveMove(InitialFEN, input, legal); err == nil {
			t.Errorf("%q: resolved to %q, want an error", input, uci)
		}
	}
}

func TestResolveMoveDistinguishesBishopFromBFile(t *testing.T) {
	const fen = "B3k3/8/8/8/8/8/B7/4K3 w - - 0 1"
	uci, san, err := resolveMove(fen, "B2d5", []string{"a2d5", "a8d5"})
	if err != nil || uci != "a2d5" || san != "B2d5" {
		t.Errorf("got %q, %q, %v", uci, san, err)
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

func TestCheckmateBeatsFiftyMoveRule(t *testing.T) {
	stockfish := startTestEngine(t)
	game := Game{FEN: "R3k3/8/4K3/8/8/8/8/8 b - - 100 90"}
	if _, err := game.updateResult(stockfish); err != nil || game.Result != "1-0" {
		t.Errorf("got %q, %v; want 1-0", game.Result, err)
	}
}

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

func TestBestMoveSearchesPositionFromHistory(t *testing.T) {
	stockfish := startTestEngine(t)
	game := playMoves(t, stockfish, "f2f3 e7e5 g2g4")
	if best, err := stockfish.BestMove(game.History, 5, MaxSkill); err != nil || best != "d8h4" {
		t.Errorf("got %q, %v; want the mate d8h4", best, err)
	}
}

func TestPGNRoundTrip(t *testing.T) {
	stockfish := startTestEngine(t)
	want := playMoves(t, stockfish, "f2f3 e7e5 g2g4 d8h4")
	want.PlayerColor = "b"
	path := filepath.Join(t.TempDir(), "my game.pgn")
	if err := savePGN(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := loadPGN(stockfish, path, "w")
	if err != nil || !reflect.DeepEqual(got, want) || got.Result != "0-1" {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestLoadPGNReadsOnlyFirstGame(t *testing.T) {
	stockfish := startTestEngine(t)
	path := filepath.Join(t.TempDir(), "two.pgn")
	games := "[White \"Player\"]\n\n1. e4 e5 1-0\n\n[Black \"Player\"]\n\n1. d4 0-1\n"
	if err := os.WriteFile(path, []byte(games), 0644); err != nil {
		t.Fatal(err)
	}
	game, err := loadPGN(stockfish, path, "w")
	if err != nil || len(game.History) != 2 || game.Result != "1-0" || game.PlayerColor != "w" {
		t.Errorf("got %+v, %v", game, err)
	}
}

func TestBoardHighlightsLastMove(t *testing.T) {
	game := newGame("w")
	config := Config{Theme: "classic", Pieces: "letters"}
	highlight := colorCode(48, themes["classic"].LastMove)
	countPerLine := func() (counts []int) {
		for _, line := range boardLines(game, config, false) {
			counts = append(counts, strings.Count(line, highlight))
		}
		return counts
	}

	if got, want := countPerLine(), make([]int, 10); !reflect.DeepEqual(got, want) {
		t.Errorf("new game: got %v, want no highlights", got)
	}
	// The board follows two header lines, so rank 4 is line 6 and rank 2 is line 8.
	game.History = []Move{{UCI: "e2e4"}}
	if got, want := countPerLine(), []int{0, 0, 0, 0, 0, 0, 1, 0, 1, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("after e2e4: got %v, want %v", got, want)
	}
}
