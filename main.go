package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
)

type Config struct {
	StockfishPath string
	Depth         int
	Skill         int
	Threads       int
	HashMB        int
	NoColor       bool
	Theme         string
	Pieces        string
}

func parseConfig(args []string) (Config, error) {
	config := Config{
		StockfishPath: DefaultStockfishName,
		Depth:         8,
		Skill:         MaxSkill,
		Threads:       runtime.NumCPU(),
		HashMB:        256,
		Theme:         "classic",
		Pieces:        "unicode",
	}

	flags := flag.NewFlagSet("chess-cli", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: chess-cli [options]")
		fmt.Fprintln(os.Stderr, "Options:")
		flags.VisitAll(func(option *flag.Flag) {
			fmt.Fprintf(os.Stderr, "  -%s (default %s): %s\n", option.Name, option.DefValue, option.Usage)
		})
	}
	flags.StringVar(&config.StockfishPath, "stockfish", config.StockfishPath, "Stockfish executable path")
	flags.IntVar(&config.Depth, "depth", config.Depth, "search depth")
	flags.IntVar(&config.Skill, "skill", config.Skill, "Stockfish skill level, 0 (weakest) to 20")
	flags.IntVar(&config.Threads, "threads", config.Threads, "Stockfish threads")
	flags.IntVar(&config.HashMB, "hash-mb", config.HashMB, "Stockfish hash size in MB")
	flags.BoolVar(&config.NoColor, "no-color", false, "disable terminal colors")
	flags.StringVar(&config.Theme, "theme", config.Theme, "board theme (classic|midnight|forest)")
	flags.StringVar(&config.Pieces, "pieces", config.Pieces, "piece style (unicode|letters)")

	if err := flags.Parse(args); err != nil {
		return config, err
	}
	if flags.NArg() > 0 {
		return config, fmt.Errorf("unexpected argument %q; run chess-cli -h for usage", flags.Arg(0))
	}
	if config.Depth < 1 || config.Threads < 1 || config.HashMB < 1 {
		return config, errors.New("depth, threads, and hash-mb must be positive integers")
	}
	if config.Skill < 0 || config.Skill > MaxSkill {
		return config, fmt.Errorf("skill must be between 0 and %d", MaxSkill)
	}
	var err error
	if config.Theme, err = parseTheme(config.Theme); err != nil {
		return config, err
	}
	config.Pieces, err = parsePieceStyle(config.Pieces)
	return config, err
}

func main() {
	config, err := parseConfig(os.Args[1:])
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
