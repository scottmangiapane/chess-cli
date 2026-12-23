package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	config, err := parseConfig(os.Args[1:], defaultConfigPath())
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	colorsEnabled = !config.NoColor

	stockfish, err := startStockfish(config.StockfishPath, config.Threads, config.HashMB)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Stockfish:", err)
		os.Exit(1)
	}

	s := newSession(stockfish, config, os.Stdin)
	if err := s.run(); err != nil {
		fmt.Fprintln(os.Stderr, "Stockfish:", err)
		s.saveRecovery()
		stockfish.terminate()
		os.Exit(1)
	}
	stockfish.Close()
}
