package main

import (
	"fmt"
	"regexp"
	"strings"
)

var uciMovePattern = regexp.MustCompile(`^[a-h][1-8][a-h][1-8][qrbn]?$`)

func isUCIMove(move string) bool {
	return uciMovePattern.MatchString(move)
}

// sanBase converts a legal UCI move to SAN without a check or checkmate suffix.
func sanBase(fen, move string, legal []string) string {
	board := parseBoard(fen)
	from, to := move[:2], move[2:4]
	fromRow, fromCol := parseSquare(from)
	toRow, toCol := parseSquare(to)
	letter := strings.ToUpper(string(board[fromRow][fromCol]))
	capture := board[toRow][toCol] != 0

	if letter == "K" && toCol-fromCol == 2 {
		return "O-O"
	}
	if letter == "K" && fromCol-toCol == 2 {
		return "O-O-O"
	}

	san := letter + disambiguation(board, move, legal)
	if letter == "P" {
		// A pawn changing files is always a capture, even en passant, where
		// the destination square is empty.
		capture = fromCol != toCol
		san = ""
		if capture {
			san = from[:1]
		}
	}
	if capture {
		san += "x"
	}
	san += to
	if len(move) == 5 {
		san += "=" + strings.ToUpper(move[4:])
	}
	return san
}

// disambiguation returns the part of the origin square SAN needs when another
// piece of the same kind can reach the same destination.
func disambiguation(board Board, move string, legal []string) string {
	fromRow, fromCol := parseSquare(move)
	ambiguous, sameFile, sameRank := false, false, false
	for _, other := range legal {
		row, col := parseSquare(other)
		if other[:2] == move[:2] || other[2:4] != move[2:4] || board[row][col] != board[fromRow][fromCol] {
			continue
		}
		ambiguous = true
		sameFile = sameFile || col == fromCol
		sameRank = sameRank || row == fromRow
	}

	switch {
	case !ambiguous:
		return ""
	case !sameFile:
		return move[:1]
	case !sameRank:
		return move[1:2]
	default:
		return move[:2]
	}
}

func normalizeSAN(san string) string {
	san = strings.ReplaceAll(san, "0-0-0", "O-O-O")
	san = strings.ReplaceAll(san, "0-0", "O-O")
	return strings.TrimRight(san, "+#!?")
}

// resolveMove finds the legal move matching SAN or UCI input and returns it in
// both notations.
func resolveMove(fen, input string, legal []string) (uci, san string, err error) {
	// SAN goes first because "B2d5" is a bishop move, not the pawn move b2d5.
	want := normalizeSAN(input)
	for _, candidate := range legal {
		if san := sanBase(fen, candidate, legal); san == want {
			return candidate, san, nil
		}
	}

	move := strings.ToLower(input)
	for _, candidate := range legal {
		if candidate == move {
			return candidate, sanBase(fen, candidate, legal), nil
		}
	}
	if isUCIMove(move) {
		return "", "", fmt.Errorf("illegal move: %s", move)
	}
	return "", "", fmt.Errorf("no legal move matches %q", input)
}
