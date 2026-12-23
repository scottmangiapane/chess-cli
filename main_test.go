package main

import (
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	config, err := parseConfig(nil)
	if err != nil || config.Depth != 8 || config.Skill != MaxSkill || config.Theme != "classic" || config.Pieces != "unicode" || config.NoColor {
		t.Errorf("defaults: got %+v, %v", config, err)
	}

	args := "-stockfish sf -depth 3 -skill 0 -threads 2 -hash-mb 32 -no-color -theme FOREST -pieces letters"
	want := Config{StockfishPath: "sf", Depth: 3, Skill: 0, Threads: 2, HashMB: 32, NoColor: true, Theme: "forest", Pieces: "letters"}
	if config, err := parseConfig(strings.Fields(args)); err != nil || config != want {
		t.Errorf("all options: got %+v, %v", config, err)
	}
}

func TestParseConfigRejectsInvalidOptions(t *testing.T) {
	for _, args := range []string{
		"-depth 0", "-depth x", "-threads 0", "-hash-mb 0", "-skill -1", "-skill 21",
		"-theme nope", "-pieces nope", "-unknown", "extra",
	} {
		if config, err := parseConfig(strings.Fields(args)); err == nil {
			t.Errorf("%s: got %+v, want an error", args, config)
		}
	}
	if _, err := parseConfig([]string{"-h"}); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: got %v", err)
	}
}
