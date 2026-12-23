package main

import "strings"

const InitialFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

// Board is indexed by row and column from Black's back rank, so a8 is [0][0].
// Pieces use FEN letters; empty squares are zero.
type Board [8][8]rune

func parseBoard(fen string) Board {
	var board Board
	for row, rank := range strings.Split(strings.Fields(fen)[0], "/") {
		col := 0
		for _, piece := range rank {
			if piece >= '1' && piece <= '8' {
				col += int(piece - '0')
			} else {
				board[row][col] = piece
				col++
			}
		}
	}
	return board
}

// parseSquare converts a valid square name such as "e4" to board indexes.
func parseSquare(name string) (row, col int) {
	return int('8' - name[1]), int(name[0] - 'a')
}

func squareName(row, col int) string {
	return string([]byte{'a' + byte(col), '8' - byte(row)})
}
