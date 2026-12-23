package main

import (
	"testing"
)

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
