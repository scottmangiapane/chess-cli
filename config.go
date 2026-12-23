package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type Config struct {
	Depth         int
	Skill         int
	Theme         string
	Pieces        string
	NoColor       bool
	StockfishPath string
	Threads       int
	HashMB        int
}

// validate checks option values and normalizes the theme and piece style.
func (config *Config) validate() error {
	if config.Threads < 1 || config.HashMB < 1 {
		return errors.New("threads and hash-mb must be positive integers")
	}
	if err := checkDepth(config.Depth); err != nil {
		return err
	}
	if err := checkSkill(config.Skill); err != nil {
		return err
	}
	var err error
	if config.Theme, err = parseTheme(config.Theme); err != nil {
		return err
	}
	config.Pieces, err = parsePieceStyle(config.Pieces)
	return err
}

// optionNames lists the options in the order that -h shows them, because the flag
// package only lists them alphabetically.
var optionNames = []string{"depth", "skill", "theme", "pieces", "no-color", "stockfish", "threads", "hash-mb"}

// parseConfig combines the built-in defaults, the config file at configPath,
// and the command-line flags in args, with later sources taking precedence.
func parseConfig(args []string, configPath string) (Config, error) {
	config := Config{
		Depth:         8,
		Skill:         MaxSkill,
		Theme:         "classic",
		Pieces:        "unicode",
		StockfishPath: DefaultStockfishName,
		Threads:       runtime.NumCPU(),
		HashMB:        256,
	}

	flags := flag.NewFlagSet("chess-cli", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: chess-cli [options]")
		fmt.Fprintln(os.Stderr, "Options:")
		for _, name := range optionNames {
			option := flags.Lookup(name)
			fmt.Fprintf(os.Stderr, "  -%s (default %s): %s\n", option.Name, option.DefValue, option.Usage)
		}
		if configPath != "" {
			fmt.Fprintf(os.Stderr, "Defaults can be changed in %s\n", configPath)
		}
	}
	flags.IntVar(&config.Depth, "depth", config.Depth, "search depth")
	flags.IntVar(&config.Skill, "skill", config.Skill, "Stockfish skill level, 0 (weakest) to 20")
	flags.StringVar(&config.Theme, "theme", config.Theme, "board theme (classic|midnight|forest)")
	flags.StringVar(&config.Pieces, "pieces", config.Pieces, "piece style (unicode|letters)")
	flags.BoolVar(&config.NoColor, "no-color", false, "disable terminal colors")
	flags.StringVar(&config.StockfishPath, "stockfish", config.StockfishPath, "Stockfish executable path")
	flags.IntVar(&config.Threads, "threads", config.Threads, "Stockfish threads")
	flags.IntVar(&config.HashMB, "hash-mb", config.HashMB, "Stockfish hash size in MB")

	if err := flags.Parse(args); err != nil {
		return config, err
	}
	if flags.NArg() > 0 {
		return config, fmt.Errorf("unexpected argument %q; run chess-cli -h for usage", flags.Arg(0))
	}
	if err := config.validate(); err != nil {
		return config, err
	}
	err := applyConfigFile(flags, configPath, config.validate)
	return config, err
}

// defaultConfigPath returns where the config file is looked up, or "" if there
// is no home directory. It uses ~/.config on every platform, unlike
// os.UserConfigDir, because the file is meant to be edited by hand.
func defaultConfigPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "chess-cli", "config")
}

// applyConfigFile sets flags from the "name = value" lines in the file at path,
// skipping flags already set on the command line. It calls validate after each
// line so that errors can name the line at fault. A missing file is not an error.
func applyConfigFile(flags *flag.FlagSet, path string, validate func() error) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("config file: %w", err)
	}

	onCommandLine := map[string]bool{}
	flags.Visit(func(option *flag.Flag) { onCommandLine[option.Name] = true })

	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !found {
			return fmt.Errorf("%s:%d: expected \"name = value\", got %q", path, i+1, line)
		}
		if flags.Lookup(name) == nil {
			return fmt.Errorf("%s:%d: unknown option %q", path, i+1, name)
		}
		if onCommandLine[name] {
			continue
		}
		if err := flags.Set(name, value); err != nil {
			return fmt.Errorf("%s:%d: invalid value %q for %s: %w", path, i+1, value, name, err)
		}
		if err := validate(); err != nil {
			return fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
	}
	return nil
}

func checkDepth(depth int) error {
	if depth < 1 {
		return errors.New("depth must be a positive integer")
	}
	return nil
}

func checkSkill(skill int) error {
	if skill < 0 || skill > MaxSkill {
		return fmt.Errorf("skill must be between 0 and %d", MaxSkill)
	}
	return nil
}

func parseDepth(value string) (int, error) {
	return parseNumber(value, checkDepth)
}

func parseSkill(value string) (int, error) {
	return parseNumber(value, checkSkill)
}

func parseNumber(value string, check func(int) error) (int, error) {
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", value)
	}
	return number, check(number)
}

func parseTheme(value string) (string, error) {
	return parseChoice("theme", value, themeNames)
}

func parsePieceStyle(value string) (string, error) {
	return parseChoice("pieces", value, pieceStyles)
}

func parseChoice(kind, value string, choices []string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, choice := range choices {
		if value == choice {
			return value, nil
		}
	}
	return "", fmt.Errorf("invalid %s %q; choose one of: %s", kind, value, strings.Join(choices, ", "))
}
