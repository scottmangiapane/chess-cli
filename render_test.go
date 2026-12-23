package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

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

func disableColors(t *testing.T) {
	t.Helper()
	colorsEnabled = false
	t.Cleanup(func() { colorsEnabled = true })
}

func TestBoardOrientation(t *testing.T) {
	disableColors(t)
	config := Config{Theme: "classic", Pieces: "letters"}
	for _, color := range []string{"w", "b"} {
		for _, compact := range []bool{false, true} {
			lines := boardLines(newGame(color), config, compact)
			labels, top, bottom := lines[1], lines[2], lines[9]
			ownKing, ownRank := "K", "1"
			if color == "b" {
				ownKing, ownRank = "k", "8"
			}
			if !strings.HasPrefix(bottom, ownRank) || !strings.Contains(bottom, ownKing) {
				t.Errorf("%s, compact %v: player's pieces are not at the bottom: %q", color, compact, bottom)
			}
			column := strings.Index(labels, "e")
			if strings.Index(bottom, ownKing) != column || strings.IndexAny(top, "Kk") != column {
				t.Errorf("%s, compact %v: kings are not under the e label:\n%s", color, compact, strings.Join(lines, "\n"))
			}
		}
	}
}

func TestPanelShowsRecentMovesAndResult(t *testing.T) {
	disableColors(t)
	game := newGame("w")
	game.Result = "1-0"
	for i := 0; i < 11; i++ {
		game.History = append(game.History, Move{SAN: fmt.Sprintf("m%d", i)})
	}
	panel := strings.Join(panelLines(game, Config{Theme: "classic"}, "a notice", 32), "\n")
	for _, want := range []string{"2 earlier moves\n3. m4 m5\n", "\n6. m10\n", "1-0", "a notice"} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel is missing %q:\n%s", want, panel)
		}
	}
}

func TestWrapText(t *testing.T) {
	got := wrapText("one two three extraordinary", 9)
	if want := []string{"one two", "three", "extraordinary"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVisibleLengthIgnoresColors(t *testing.T) {
	const text = "♔ e4"
	if got, want := visibleLength(paint(text, "#ffffff", "#000000")), utf8.RuneCountInString(text); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
