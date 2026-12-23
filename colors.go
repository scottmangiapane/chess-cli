package main

import "fmt"

// Theme holds hex colors. Text painted with an empty color is left plain.
type Theme struct {
	LightSquare string
	DarkSquare  string
	LastMove    string
	WhitePiece  string
	BlackPiece  string
	Text        string
	Muted       string
	Accent      string
}

var themes = map[string]Theme{
	"classic": {
		LightSquare: "#f0d9b5", DarkSquare: "#b58863", LastMove: "#a9a238",
		WhitePiece: "#fffdf4", BlackPiece: "#171717", Text: "#eeeeee", Muted: "#a3a3a3", Accent: "#e0b35a",
	},
	"midnight": {
		LightSquare: "#718096", DarkSquare: "#334155", LastMove: "#0e7490",
		WhitePiece: "#f8fafc", BlackPiece: "#111827", Text: "#e2e8f0", Muted: "#94a3b8", Accent: "#38bdf8",
	},
	"forest": {
		LightSquare: "#e4e8cf", DarkSquare: "#6b8e5a", LastMove: "#c9a227",
		WhitePiece: "#fffdf0", BlackPiece: "#102015", Text: "#e7efe1", Muted: "#a5b99f", Accent: "#c1dc91",
	},
}

var themeNames = []string{"classic", "midnight", "forest"}

// theme returns the chosen theme, or one without colors if they are disabled.
func (config *Config) theme() Theme {
	if config.NoColor {
		return Theme{}
	}
	return themes[config.Theme]
}

func paint(text, foreground, background string) string {
	if foreground == "" {
		return text
	}
	return colorCode(38, foreground) + colorCode(48, background) + text + "\033[0m"
}

func paintText(text, foreground string) string {
	if foreground == "" {
		return text
	}
	return colorCode(38, foreground) + text + "\033[0m"
}

// colorCode builds a true-color ANSI sequence. kind is 38 for foreground or 48
// for background, and hex is a color such as "#f0d9b5".
func colorCode(kind int, hex string) string {
	var r, g, b int
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("\033[%d;2;%d;%d;%dm", kind, r, g, b)
}
