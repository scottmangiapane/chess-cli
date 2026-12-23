package main

import (
	"os"
	"os/exec"
	"path/filepath"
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

func TestBestMoveSearchesPositionFromHistory(t *testing.T) {
	stockfish := startTestEngine(t)
	game := playMoves(t, stockfish, "f2f3 e7e5 g2g4")
	if best, err := stockfish.BestMove(game.History, 5, MaxSkill); err != nil || best != "d8h4" {
		t.Errorf("got %q, %v; want the mate d8h4", best, err)
	}
}

func TestStartStockfishRejectsBadExecutables(t *testing.T) {
	otherEngine := filepath.Join(t.TempDir(), "engine")
	script := "#!/bin/sh\nread line\necho id name Other\necho uciok\nread line\n"
	if err := os.WriteFile(otherEngine, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		otherEngine:                        "not Stockfish",
		filepath.Join(t.TempDir(), "nope"): "was not found",
	}
	for path, want := range tests {
		if _, err := startStockfish(path, 1, 16); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error containing %q", path, err, want)
		}
	}
}
