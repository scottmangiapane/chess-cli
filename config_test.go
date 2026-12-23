package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	config, err := parseConfig(nil, "")
	if err != nil || config.Depth != 8 || config.Skill != MaxSkill || config.Theme != "classic" || config.Pieces != "unicode" || config.NoColor {
		t.Errorf("defaults: got %+v, %v", config, err)
	}

	args := "-stockfish sf -depth 3 -skill 0 -threads 2 -hash-mb 32 -no-color -theme FOREST -pieces letters"
	want := Config{StockfishPath: "sf", Depth: 3, Skill: 0, Threads: 2, HashMB: 32, NoColor: true, Theme: "forest", Pieces: "letters"}
	if config, err := parseConfig(strings.Fields(args), ""); err != nil || config != want {
		t.Errorf("all options: got %+v, %v", config, err)
	}
}

func TestParseConfigRejectsInvalidOptions(t *testing.T) {
	for _, args := range []string{
		"-depth 0", "-depth x", "-threads 0", "-hash-mb 0", "-skill -1", "-skill 21",
		"-theme nope", "-pieces nope", "-unknown", "extra",
	} {
		if config, err := parseConfig(strings.Fields(args), ""); err == nil {
			t.Errorf("%s: got %+v, want an error", args, config)
		}
	}
	if _, err := parseConfig([]string{"-h"}, ""); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: got %v", err)
	}
}

func TestUsageListsEveryOption(t *testing.T) {
	stderr := os.Stderr
	defer func() { os.Stderr = stderr }()
	output, err := os.Create(filepath.Join(t.TempDir(), "usage"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	os.Stderr = output
	_, _ = parseConfig([]string{"-h"}, "")

	usage, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Count(string(usage), "\n  -"), reflect.TypeOf(Config{}).NumField(); got != want {
		t.Errorf("got %d options, want %d:\n%s", got, want, usage)
	}
}

func writeConfig(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigFile(t *testing.T) {
	path := writeConfig(t, "# preferences\n\ntheme = MIDNIGHT\r\n  pieces=letters\ndepth = 12\nno-color = true\nstockfish = /opt/a b=c#d/sf\n")

	config, err := parseConfig(nil, path)
	if err != nil || config.Theme != "midnight" || config.Pieces != "letters" || config.Depth != 12 ||
		!config.NoColor || config.StockfishPath != "/opt/a b=c#d/sf" || config.Skill != MaxSkill {
		t.Errorf("file: got %+v, %v", config, err)
	}

	config, err = parseConfig(strings.Fields("-depth 3 -no-color=false"), path)
	if err != nil || config.Depth != 3 || config.NoColor || config.Theme != "midnight" {
		t.Errorf("flags should override the file: got %+v, %v", config, err)
	}

	// A flag wins even when it repeats the built-in default.
	if config, err = parseConfig(strings.Fields("-depth 8"), path); err != nil || config.Depth != 8 {
		t.Errorf("explicit default: got %+v, %v", config, err)
	}
}

func TestConfigFileMissing(t *testing.T) {
	config, err := parseConfig(nil, filepath.Join(t.TempDir(), "nope", "config"))
	if err != nil || config.Depth != 8 {
		t.Errorf("got %+v, %v", config, err)
	}
}

func TestConfigFileErrorsNameTheLine(t *testing.T) {
	for _, line := range []string{
		"depth", "dpeth = 3", "-depth = 3", "help = true", "depth = x", "depth = 0",
		"skill = 21", "theme = nope", "pieces = nope", "no-color = maybe", "= 3",
	} {
		path := writeConfig(t, "# comment\n"+line+"\nhash-mb = 32\n")
		_, err := parseConfig(nil, path)
		if err == nil || !strings.HasPrefix(err.Error(), path+":2: ") {
			t.Errorf("%q: got %v, want an error at line 2", line, err)
		}
		if _, err := parseConfig([]string{"-h"}, path); !errors.Is(err, flag.ErrHelp) {
			t.Errorf("%q: -h should ignore a broken file, got %v", line, err)
		}
	}
}

func TestDefaultConfigPath(t *testing.T) {
	home, xdg := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for dir, want := range map[string]string{
		"":         filepath.Join(home, ".config", "chess-cli", "config"),
		"relative": filepath.Join(home, ".config", "chess-cli", "config"),
		xdg:        filepath.Join(xdg, "chess-cli", "config"),
	} {
		t.Setenv("XDG_CONFIG_HOME", dir)
		if got := defaultConfigPath(); got != want {
			t.Errorf("XDG_CONFIG_HOME=%q: got %q, want %q", dir, got, want)
		}
	}
}
