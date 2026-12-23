package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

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

func TestTokenizePGNMovetextComments(t *testing.T) {
	want := []string{"e4", "e5", "*"}
	for _, input := range []string{
		"1. e4{a { b}e5 *",
		"1. e4 (1. d4 {:)} d5) e5 *",
		"1. e4 (1. d4 {:(} d5) e5 *",
		"1. e4 (1. d4 ; :)\n d5) e5 *",
		"1. e4 {; (} e5 *",
	} {
		if got, err := tokenizePGNMovetext(input); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q, %v; want %q", input, got, err, want)
		}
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

func TestLoadPGNRejectsInvalidFiles(t *testing.T) {
	stockfish := startTestEngine(t)
	tests := map[string]string{
		"illegal move":    "1. e4 e4 *",
		"unclosed note":   "1. e4 {oops",
		"bad result":      "[Result \"2-0\"]\n\n1. e4",
		"custom position": "[FEN \"4k3/8/8/8/8/8/8/4K2R w K - 0 1\"]\n\n1. e4 *",
	}
	for name, content := range tests {
		path := filepath.Join(t.TempDir(), "bad.pgn")
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		if game, err := loadPGN(stockfish, path, "w"); err == nil {
			t.Errorf("%s: loaded %+v, want an error", name, game)
		}
	}
}
