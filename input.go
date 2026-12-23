package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// lineReader reads the player's input one line at a time. In a terminal, the
// line can be edited with the arrow keys before it is entered.
type lineReader struct {
	scanner *bufio.Scanner
	editor  *term.Terminal // Nil unless input and output are both a terminal.
	fd      int
	closed  bool
}

func newLineReader(input io.Reader) *lineReader {
	file, ok := input.(*os.File)
	if ok && term.IsTerminal(int(file.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		return &lineReader{editor: newEditor(file, os.Stdout), fd: int(file.Fd())}
	}
	return &lineReader{scanner: bufio.NewScanner(input)}
}

// read shows the prompt and returns the next line, or false once the input has
// ended (including by Ctrl-C or Ctrl-D in a terminal).
func (r *lineReader) read(prompt string) (string, bool) {
	if r.closed {
		return "", false
	}
	if r.editor == nil {
		fmt.Print(prompt)
		r.closed = !r.scanner.Scan()
		return r.scanner.Text(), !r.closed
	}

	// Use raw mode only while reading, so that Ctrl-C still works while
	// Stockfish is thinking.
	_ = r.editor.SetSize(terminalWidth(), 1)
	state, err := term.MakeRaw(r.fd)
	if err != nil {
		r.closed = true
		return "", false
	}
	defer term.Restore(r.fd, state)
	r.editor.SetPrompt(prompt)
	line, err := r.editor.ReadLine()
	if err != nil {
		r.closed = true
		fmt.Print("\r\n")
		return "", false
	}
	return line, true
}

func newEditor(input io.Reader, output io.Writer) *term.Terminal {
	return term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{enterReader{input}, output}, "")
}

// enterReader turns newlines into the carriage returns that the editor expects.
// The terminal sends newlines for lines typed while Stockfish is thinking.
type enterReader struct{ io.Reader }

func (r enterReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	copy(p, bytes.ReplaceAll(p[:n], []byte("\n"), []byte("\r")))
	return n, err
}
