package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestSession returns a session that will read the given lines as input.
func newTestSession(t *testing.T, lines ...string) *session {
	t.Helper()
	config := Config{Depth: 5, Skill: MaxSkill, Theme: "classic", Pieces: "unicode"}
	input := strings.NewReader(strings.Join(lines, "\n") + "\n")
	return newSession(startTestEngine(t), config, input)
}

func expectNotice(t *testing.T, s *session, input, want string) {
	t.Helper()
	if got := s.execute(input); !strings.Contains(got, want) {
		t.Errorf("%s: got notice %q, want %q", input, got, want)
	}
}

func expectGame(t *testing.T, s *session, plies int, result, color string) {
	t.Helper()
	if len(s.game.History) != plies || s.game.Result != result || s.game.PlayerColor != color {
		t.Errorf("got %d plies, result %s, playing %s; want %d, %s, %s",
			len(s.game.History), s.game.Result, s.game.PlayerColor, plies, result, color)
	}
}

func TestSessionRun(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		plies int
		color string
	}{
		{"Stockfish replies", []string{"e4"}, 2, "w"},
		{"undo takes back both moves", []string{"e4", "a3", "undo"}, 2, "w"},
		{"Stockfish opens as White", []string{"new black"}, 1, "b"},
		{"undo as Black", []string{"new black", "a6", "undo"}, 1, "b"},
		{"undo cannot remove Stockfish's opening move", []string{"new black", "undo"}, 1, "b"},
		{"help and fen consume the next line", []string{"help", "e4", "fen", "e4"}, 0, "w"},
		{"quit stops reading", []string{"quit", "e4"}, 0, "w"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := newTestSession(t, test.lines...)
			if err := s.run(); err != nil {
				t.Fatal(err)
			}
			expectGame(t, s, test.plies, "*", test.color)
		})
	}
}

func TestSettings(t *testing.T) {
	s := &session{config: Config{Depth: 8, Skill: 20, Theme: "classic", Pieces: "unicode"}}
	for _, input := range []string{"depth 0", "depth x", "depth 1 2", "skill -1", "skill 21", "theme nope", "pieces nope"} {
		before := s.config
		if notice := s.execute(input); notice == "" || s.config != before {
			t.Errorf("%s: got notice %q and %+v, want it rejected", input, notice, s.config)
		}
	}
	for _, input := range []string{"depth 12", "SKILL 0", "theme Forest", "pieces letters"} {
		expectNotice(t, s, input, "set to")
	}
	if want := (Config{Depth: 12, Skill: 0, Theme: "forest", Pieces: "letters"}); s.config != want {
		t.Errorf("got %+v, want %+v", s.config, want)
	}
	expectNotice(t, s, "depth", "12")
}

func TestIllegalMoveLeavesGameUnchanged(t *testing.T) {
	s := newTestSession(t)
	expectNotice(t, s, "e5", "no legal move")
	expectGame(t, s, 0, "*", "w")
}

func TestHintDoesNotPlayTheMove(t *testing.T) {
	s := newTestSession(t)
	s.game = playMoves(t, s.stockfish, "f2f3 e7e5 g2g4")
	expectNotice(t, s, "hint", "Qh4")
	expectGame(t, s, 3, "*", "w")
}

func TestResign(t *testing.T) {
	for color, result := range map[string]string{"w": "0-1", "b": "1-0"} {
		s := newTestSession(t)
		s.game = playMoves(t, s.stockfish, "e2e4 e7e5")
		s.game.PlayerColor = color
		s.execute("resign")
		expectGame(t, s, 2, result, color)
		expectNotice(t, s, "Nf3", "ended")
		expectNotice(t, s, "hint", "ended")
		expectNotice(t, s, "resign", "ended")
		expectGame(t, s, 2, result, color)
		expectNotice(t, s, "undo", "resumed")
		expectGame(t, s, 2, "*", color)
	}
}

func TestUndoAfterCheckmateTakesBackTheTurn(t *testing.T) {
	s := newTestSession(t)
	s.game = playMoves(t, s.stockfish, "f2f3 e7e5 g2g4 d8h4")
	expectGame(t, s, 4, "0-1", "w")
	s.execute("undo")
	expectGame(t, s, 2, "*", "w")
}

func TestSaveConfirmsBeforeOverwriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my game.pgn")
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	s := newTestSession(t, "n", "y") // Any later question gets no answer, which means no.

	expectNotice(t, s, "save "+path, "Not saved")
	if content, _ := os.ReadFile(path); string(content) != "original" {
		t.Errorf("the file was changed: %q", content)
	}
	expectNotice(t, s, "save "+path, "Saved")
	expectNotice(t, s, "save "+path, "Saved")
	s.execute("new")
	expectNotice(t, s, "save "+path, "Not saved")
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.pgn")
	s := newTestSession(t)
	s.game = playMoves(t, s.stockfish, "e2e4 e7e5 g1f3")
	s.game.PlayerColor = "b"
	s.execute("save " + path)
	s.execute("new white")

	expectNotice(t, s, "load "+path+".missing", "Load failed")
	expectGame(t, s, 0, "*", "w")
	expectNotice(t, s, "load "+path, "3 half-moves")
	expectGame(t, s, 3, "*", "b")
}

func TestFileArgument(t *testing.T) {
	for input, want := range map[string]string{"save": DefaultPGNFile, "SAVE  a b.pgn": "a b.pgn"} {
		if got := fileArgument(input); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestRecoveryAfterStockfishFails(t *testing.T) {
	s := newTestSession(t)
	s.execute("e4")
	s.stockfish.terminate()
	if err := s.run(); err == nil {
		t.Fatal("run succeeded without Stockfish")
	}

	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.Chdir(directory); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(original) })

	s.saveRecovery()
	files, _ := filepath.Glob(filepath.Join(directory, "recovered-*.pgn"))
	if len(files) != 1 {
		t.Fatalf("got recovery files %q, want one", files)
	}
	game, err := loadPGN(startTestEngine(t), files[0], "b")
	if err != nil || len(game.History) != 1 || game.Result != "*" || game.PlayerColor != "w" {
		t.Errorf("got %+v, %v", game, err)
	}
}
