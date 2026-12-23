package main

import (
	"strconv"
	"strings"
)

type Move struct {
	UCI    string
	SAN    string
	Before string
	After  string
}

// Game always starts from the standard position. Colors are "w" or "b", and
// Result uses PGN notation, with "*" meaning the game is still in progress.
type Game struct {
	FEN         string
	History     []Move
	Result      string
	PlayerColor string
}

func newGame(playerColor string) Game {
	return Game{FEN: InitialFEN, Result: "*", PlayerColor: playerColor}
}

// play applies a legal move. san must not have a check suffix yet.
func (g *Game) play(stockfish *Stockfish, uci, san string) error {
	after, inCheck, err := stockfish.Inspect(g.FEN, uci)
	if err != nil {
		return err
	}
	if inCheck {
		replies, err := stockfish.LegalMoves(after)
		if err != nil {
			return err
		}
		if len(replies) == 0 {
			san += "#"
		} else {
			san += "+"
		}
	}
	g.History = append(g.History, Move{UCI: uci, SAN: san, Before: g.FEN, After: after})
	g.FEN = after
	return nil
}

// updateResult sets Result from the rules of chess and returns a message
// describing how the game ended, if it did.
func (g *Game) updateResult(stockfish *Stockfish) (string, error) {
	legal, err := stockfish.LegalMoves(g.FEN)
	if err != nil {
		return "", err
	}
	if len(legal) > 0 {
		notice := g.drawNotice()
		g.Result = "*"
		if notice != "" {
			g.Result = "1/2-1/2"
		}
		return notice, nil
	}

	_, inCheck, err := stockfish.Inspect(g.FEN)
	if err != nil {
		return "", err
	}
	if !inCheck {
		g.Result = "1/2-1/2"
		return "Draw by stalemate.", nil
	}
	if sideToMove(g.FEN) == "w" {
		g.Result = "0-1"
		return "Checkmate. Black wins.", nil
	}
	g.Result = "1-0"
	return "Checkmate. White wins.", nil
}

// drawNotice covers the draws that can happen while legal moves remain.
func (g *Game) drawNotice() string {
	if insufficientMaterial(g.FEN) {
		return "Draw by insufficient material."
	}

	current := positionKey(g.FEN)
	seen := 0
	if positionKey(InitialFEN) == current {
		seen++
	}
	for _, move := range g.History {
		if positionKey(move.After) == current {
			seen++
		}
	}
	if seen >= 3 {
		return "Draw by threefold repetition."
	}

	halfmoves, err := strconv.Atoi(strings.Fields(g.FEN)[4])
	if err == nil && halfmoves >= 100 {
		return "Draw by the fifty-move rule."
	}
	return ""
}

// undo returns to the player's previous turn, taking back Stockfish's reply if
// there was one. It reports whether there was a turn to undo.
func (g *Game) undo() bool {
	remove := 1
	if sideToMove(g.FEN) == g.PlayerColor {
		remove = 2
	}
	if len(g.History) < remove {
		return false
	}
	keep := len(g.History) - remove
	g.FEN = g.History[keep].Before
	g.History = g.History[:keep]
	g.Result = "*"
	return true
}

func sideToMove(fen string) string {
	return strings.Fields(fen)[1]
}

func colorName(color string) string {
	if color == "b" {
		return "Black"
	}
	return "White"
}

// positionKey drops the move counters from a FEN, leaving the fields that
// decide whether two positions are the same for repetition purposes.
func positionKey(fen string) string {
	return strings.Join(strings.Fields(fen)[:4], " ")
}

// insufficientMaterial reports positions where neither side can ever mate:
// bare kings, a single minor piece, or only bishops on one square color.
func insufficientMaterial(fen string) bool {
	board := parseBoard(fen)
	knights := 0
	var bishops [2]int
	for r, rank := range board {
		for f, piece := range rank {
			switch piece {
			case 0, 'K', 'k':
			case 'N', 'n':
				knights++
			case 'B', 'b':
				bishops[(r+f)%2]++
			default:
				return false
			}
		}
	}
	if knights > 0 {
		return knights == 1 && bishops[0]+bishops[1] == 0
	}
	return bishops[0] == 0 || bishops[1] == 0
}
