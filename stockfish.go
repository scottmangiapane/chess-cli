package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultStockfishName = "stockfish"
	StockfishCommandWait = 10 * time.Second
	StockfishMaxThink    = 30 * time.Second
	MaxSkill             = 20
)

type Stockfish struct {
	cmd   *exec.Cmd
	input io.WriteCloser
	lines chan string
}

func resolveStockfishPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = DefaultStockfishName
	}

	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expand Stockfish path %q: %w", path, err)
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}

	resolved, err := exec.LookPath(path)
	if err != nil {
		if path == DefaultStockfishName {
			return "", errors.New("Stockfish was not found on PATH; install it or specify its executable with -stockfish")
		}
		return "", fmt.Errorf("Stockfish executable %q was not found or is not executable: %w", path, err)
	}
	return resolved, nil
}

func startStockfish(path string, threads, hashMB int) (*Stockfish, error) {
	resolved, err := resolveStockfishPath(path)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(resolved)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open Stockfish input: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("open Stockfish output: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("start Stockfish at %q: %w", resolved, err)
	}

	s := &Stockfish{cmd: cmd, input: stdin, lines: make(chan string, 1024)}
	go func() {
		defer close(s.lines)
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 4096), 1024*1024)
		for scanner.Scan() {
			s.lines <- scanner.Text()
		}
	}()

	fail := func(err error) (*Stockfish, error) {
		s.terminate()
		if details := strings.TrimSpace(stderr.String()); details != "" {
			err = fmt.Errorf("%w (Stockfish stderr: %s)", err, details)
		}
		return nil, err
	}

	name, err := s.handshake()
	if err != nil {
		return fail(fmt.Errorf("Stockfish did not complete its UCI handshake: %w", err))
	}
	if !strings.Contains(strings.ToLower(name), "stockfish") {
		return fail(fmt.Errorf("%q identified itself as %q, not Stockfish", resolved, name))
	}

	if err := s.Send(fmt.Sprintf("setoption name Threads value %d", threads)); err != nil {
		return fail(err)
	}
	if err := s.Send(fmt.Sprintf("setoption name Hash value %d", hashMB)); err != nil {
		return fail(err)
	}
	if err := s.Ready(); err != nil {
		return fail(fmt.Errorf("initialize Stockfish: %w", err))
	}
	if err := s.NewGame(); err != nil {
		return fail(fmt.Errorf("initialize new Stockfish game: %w", err))
	}

	// This client uses Stockfish's perft and debug commands for chess rules
	// and position inspection. Verify both before allowing a game to start.
	moves, err := s.LegalMoves(InitialFEN)
	if err != nil {
		return fail(fmt.Errorf("Stockfish perft check failed: %w", err))
	}
	if len(moves) != 20 {
		return fail(fmt.Errorf("Stockfish perft check returned %d opening moves; expected 20", len(moves)))
	}
	fen, _, err := s.Inspect(InitialFEN)
	if err != nil {
		return fail(fmt.Errorf("Stockfish position-inspection check failed: %w", err))
	}
	if fen != InitialFEN {
		return fail(fmt.Errorf("Stockfish position-inspection check returned unexpected FEN %q", fen))
	}

	return s, nil
}

func (s *Stockfish) Send(command string) error {
	if _, err := fmt.Fprintln(s.input, command); err != nil {
		return fmt.Errorf("write to Stockfish: %w", err)
	}
	return nil
}

// readUntil passes each line of output to handle until it returns true.
func (s *Stockfish) readUntil(timeout time.Duration, handle func(line string) bool) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				return errors.New("Stockfish closed its output")
			}
			if handle(strings.TrimSpace(line)) {
				return nil
			}
		case <-timer.C:
			return fmt.Errorf("Stockfish did not respond within %s", timeout)
		}
	}
}

// handshake switches the engine to UCI mode and returns its name.
func (s *Stockfish) handshake() (string, error) {
	if err := s.Send("uci"); err != nil {
		return "", err
	}
	var name string
	err := s.readUntil(StockfishCommandWait, func(line string) bool {
		if strings.HasPrefix(line, "id name ") {
			name = strings.TrimPrefix(line, "id name ")
		}
		return line == "uciok"
	})
	return name, err
}

func (s *Stockfish) Ready() error {
	if err := s.Send("isready"); err != nil {
		return err
	}
	return s.readUntil(StockfishCommandWait, func(line string) bool {
		return line == "readyok"
	})
}

func (s *Stockfish) NewGame() error {
	if err := s.Send("ucinewgame"); err != nil {
		return err
	}
	return s.Ready()
}

// Close asks Stockfish to exit; terminate is for when it may not be responding.
func (s *Stockfish) Close() {
	_ = s.Send("quit")
	_ = s.input.Close()
	_ = s.cmd.Wait()
}

func (s *Stockfish) terminate() {
	_ = s.input.Close()
	_ = s.cmd.Process.Kill()
	_ = s.cmd.Wait()
}

func (s *Stockfish) Position(fen string, moves ...string) error {
	command := "position fen " + fen
	if len(moves) > 0 {
		command += " moves " + strings.Join(moves, " ")
	}
	return s.Send(command)
}

func (s *Stockfish) LegalMoves(fen string) ([]string, error) {
	if err := s.Position(fen); err != nil {
		return nil, err
	}
	if err := s.Send("go perft 1"); err != nil {
		return nil, err
	}
	var moves []string
	err := s.readUntil(StockfishCommandWait, func(line string) bool {
		if move, _, found := strings.Cut(line, ":"); found && isUCIMove(move) {
			moves = append(moves, move)
		}
		return strings.HasPrefix(line, "Nodes searched:")
	})
	return moves, err
}

// Inspect plays moves from fen and returns the resulting FEN and whether the
// side to move is in check.
func (s *Stockfish) Inspect(fen string, moves ...string) (string, bool, error) {
	if err := s.Position(fen, moves...); err != nil {
		return "", false, err
	}
	if err := s.Send("d"); err != nil {
		return "", false, err
	}
	if err := s.Send("isready"); err != nil {
		return "", false, err
	}
	var after string
	var inCheck, sawCheckers bool
	err := s.readUntil(StockfishCommandWait, func(line string) bool {
		if strings.HasPrefix(line, "Fen:") {
			after = strings.TrimSpace(strings.TrimPrefix(line, "Fen:"))
		}
		if strings.HasPrefix(line, "Checkers:") {
			inCheck = strings.TrimSpace(strings.TrimPrefix(line, "Checkers:")) != ""
			sawCheckers = true
		}
		return line == "readyok"
	})
	if err == nil && (after == "" || !sawCheckers) {
		err = errors.New("Stockfish did not describe the position")
	}
	return after, inCheck, err
}

// BestMove searches the position reached by playing history from the standard
// starting position. Stockfish needs the moves, not just the current FEN, to
// recognize repetitions.
func (s *Stockfish) BestMove(history []Move, depth, skill int) (string, error) {
	if err := s.Send(fmt.Sprintf("setoption name Skill Level value %d", skill)); err != nil {
		return "", err
	}
	moves := make([]string, len(history))
	for i, move := range history {
		moves[i] = move.UCI
	}
	if err := s.Position(InitialFEN, moves...); err != nil {
		return "", err
	}
	if err := s.Send(fmt.Sprintf("go depth %d movetime %d", depth, StockfishMaxThink.Milliseconds())); err != nil {
		return "", err
	}

	var best string
	err := s.readUntil(StockfishMaxThink+StockfishCommandWait, func(line string) bool {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "bestmove" {
			return false
		}
		best = fields[1]
		return true
	})
	if err == nil && !isUCIMove(best) {
		err = errors.New("Stockfish found no move")
	}
	return best, err
}
