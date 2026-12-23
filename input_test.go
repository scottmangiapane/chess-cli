package main

import (
	"io"
	"strings"
	"testing"
)

func TestEditorKeys(t *testing.T) {
	const left, right, up, home, end = "\x1b[D", "\x1b[C", "\x1b[A", "\x1b[H", "\x1b[F"
	const backspace = "\x7f"
	tests := []struct{ name, keys, want string }{
		{"left arrow", "bxc5" + strings.Repeat(left, 3) + backspace + "e\r", "exc5"},
		{"right arrow", "bxc5" + home + right + backspace + "e\r", "exc5"},
		{"home and end", "xc" + home + "e" + end + "5\r", "exc5"},
		{"newline enters the line", "e4\n", "e4"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := newEditor(strings.NewReader(test.keys), io.Discard).ReadLine()
			if err != nil || got != test.want {
				t.Errorf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}

	editor := newEditor(strings.NewReader("e4\r"+up+"\r"), io.Discard)
	for i := 0; i < 2; i++ {
		if got, err := editor.ReadLine(); err != nil || got != "e4" {
			t.Errorf("up arrow, line %d: got %q, %v", i+1, got, err)
		}
	}
}
