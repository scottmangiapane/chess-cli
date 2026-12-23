package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var pieceStyles = []string{"unicode", "letters"}

var unicodePieces = map[rune]string{
	'K': "♔", 'Q': "♕", 'R': "♖", 'B': "♗", 'N': "♘", 'P': "♙",
	'k': "♚", 'q': "♛", 'r': "♜", 'b': "♝", 'n': "♞", 'p': "♟",
}

var ansiPattern = regexp.MustCompile("\033\\[[0-9;]*m")

func renderGame(game Game, config Config, notice string, width int) {
	board := boardLines(game, config, width < 48)

	if width < 68 {
		panelWidth := 32
		if width < 36 {
			panelWidth = width - 2
		}
		fmt.Println(strings.Join(board, "\n"))
		fmt.Println()
		fmt.Println(strings.Join(panelLines(game, config, notice, panelWidth), "\n"))
		return
	}

	panel := panelLines(game, config, notice, 32)
	for i := 0; i < len(board) || i < len(panel); i++ {
		var left, right string
		if i < len(board) {
			left = board[i]
		}
		if i < len(panel) {
			right = panel[i]
		}
		fmt.Println(left + strings.Repeat(" ", 35-visibleLength(left)) + right)
	}
}

func boardLines(game Game, config Config, compact bool) []string {
	board := parseBoard(game.FEN)
	theme := themes[config.Theme]
	margin, cellEnd := "  ", " "
	if compact {
		margin, cellEnd = " ", ""
	}

	lastMove := ""
	if len(game.History) > 0 {
		lastMove = game.History[len(game.History)-1].UCI
	}

	labels := " " + margin
	for col := 0; col < 8; col++ {
		file := 'a' + rune(col)
		if game.PlayerColor == "b" {
			file = 'h' - rune(col)
		}
		labels += " " + string(file) + cellEnd
	}
	lines := []string{
		paintText(colorName(sideToMove(game.FEN))+" to move", theme.Accent),
		paintText(labels, theme.Muted),
	}

	for i := 0; i < 8; i++ {
		row := i
		if game.PlayerColor == "b" {
			row = 7 - i
		}
		line := strconv.Itoa(8-row) + margin
		for j := 0; j < 8; j++ {
			col := j
			if game.PlayerColor == "b" {
				col = 7 - j
			}
			piece := board[row][col]
			foreground, background := theme.WhitePiece, theme.DarkSquare
			if piece >= 'a' {
				foreground = theme.BlackPiece
			}
			if (row+col)%2 == 0 {
				background = theme.LightSquare
			}
			if strings.Contains(lastMove, squareName(row, col)) {
				background = theme.LastMove
			}
			line += paint(" "+pieceLabel(piece, config.Pieces)+cellEnd, foreground, background)
		}
		lines = append(lines, line)
	}
	return lines
}

func pieceLabel(piece rune, style string) string {
	if piece == 0 {
		return " "
	}
	if style == "letters" {
		return string(piece)
	}
	return unicodePieces[piece]
}

func panelLines(game Game, config Config, notice string, width int) []string {
	theme := themes[config.Theme]
	lines := []string{
		paintText("YOU: "+colorName(game.PlayerColor), theme.Text),
		paintText(fmt.Sprintf("STOCKFISH · DEPTH %d · SKILL %d", config.Depth, config.Skill), theme.Muted),
		"",
		paintText("MOVES", theme.Accent),
	}

	if len(game.History) == 0 {
		lines = append(lines, paintText("No moves yet", theme.Muted))
	}
	hidden := (len(game.History)+1)/2 - 4
	if hidden > 0 {
		lines = append(lines, paintText(fmt.Sprintf("… %d earlier moves", hidden), theme.Muted))
	} else {
		hidden = 0
	}
	for i := hidden * 2; i < len(game.History); i += 2 {
		line := fmt.Sprintf("%d. %s", i/2+1, game.History[i].SAN)
		if i+1 < len(game.History) {
			line += " " + game.History[i+1].SAN
		}
		lines = append(lines, wrapText(line, width)...)
	}

	if game.Result != "*" {
		lines = append(lines, "", paintText("RESULT: "+game.Result, theme.Accent))
	}
	if notice != "" {
		lines = append(lines, "")
		lines = append(lines, wrapText(notice, width)...)
	}
	return lines
}

func wrapText(text string, width int) []string {
	words := strings.Fields(text)
	line := words[0]
	var lines []string
	for _, word := range words[1:] {
		if len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
		} else {
			line += " " + word
		}
	}
	return append(lines, line)
}

func visibleLength(text string) int {
	return utf8.RuneCountInString(ansiPattern.ReplaceAllString(text, ""))
}

func clearScreen() {
	// Reset colors first so the screen clears to the terminal's own background.
	fmt.Print("\033[0m\033[2J\033[H")
}

func terminalWidth() int {
	command := exec.Command("stty", "size")
	command.Stdin = os.Stdin
	output, err := command.Output()
	if err != nil {
		return 80
	}
	var rows, columns int
	if _, err := fmt.Sscan(string(output), &rows, &columns); err != nil || columns < 1 {
		return 80
	}
	return columns
}
