package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const helpText = `
chess-cli — play chess against Stockfish.
You play White by default; use "new black" to play Black.

MOVES
  e4, Nf3, Bxc6+, O-O, e8=Q
  Coordinates also work: e2e4, e7e8q

COMMANDS
  help               Show help
  hint               Suggest a move
  depth [N]          Show or change search depth
  skill [0-20]       Show or change Stockfish's strength
  undo               Undo the last turn, or resume a resigned game
  save [FILE]        Save the game (default game.pgn)
  load [FILE]        Load a game (default game.pgn)
  new [white|black]  Start a new game
  theme [classic|midnight|forest]
                     Change the board theme
  pieces [unicode|letters]
                     Change how pieces are displayed
  resign             Resign the game
  fen                Print the current FEN
  quit               Exit
`

const gameOverNotice = "The game has ended. Type 'new' to start another game."

// session is the interactive loop: it owns the current game and settings, and
// turns each line of input into a command or a move.
type session struct {
	stockfish *Stockfish
	config    Config
	input     *bufio.Scanner
	game      Game
	notice    string
	savedFile string // Saving here again needs no confirmation.
}

func newSession(stockfish *Stockfish, config Config, input io.Reader) *session {
	return &session{
		stockfish: stockfish,
		config:    config,
		input:     bufio.NewScanner(input),
		game:      newGame("w"),
	}
}

// run returns nil when the player quits, or an error if Stockfish fails on
// its own turn.
func (s *session) run() error {
	for {
		if s.game.Result == "*" && sideToMove(s.game.FEN) != s.game.PlayerColor {
			clearScreen()
			fmt.Println("Stockfish is thinking...")
			if err := s.playStockfishTurn(); err != nil {
				return err
			}
		}

		clearScreen()
		renderGame(s.game, s.config, s.notice, terminalWidth())

		fmt.Print("\n> ")
		if !s.input.Scan() {
			return nil
		}
		s.notice = ""
		input := strings.TrimSpace(s.input.Text())
		if input == "" {
			continue
		}
		if strings.EqualFold(strings.Fields(input)[0], "quit") {
			return nil
		}
		s.notice = s.execute(input)
	}
}

// execute runs one line of input and returns the notice to show the player.
func (s *session) execute(input string) string {
	fields := strings.Fields(input)
	args := fields[1:]

	switch strings.ToLower(fields[0]) {
	case "help":
		fmt.Print(helpText)
		s.pause()
		return ""
	case "fen":
		// Printed outside the panel so it stays on one line for copying.
		fmt.Println("\n" + s.game.FEN)
		s.pause()
		return ""
	case "depth":
		return updateSetting("Depth", &s.config.Depth, args, parseDepth)
	case "skill":
		return updateSetting("Skill", &s.config.Skill, args, parseSkill)
	case "theme":
		return updateSetting("Theme", &s.config.Theme, args, parseTheme)
	case "pieces":
		return updateSetting("Pieces", &s.config.Pieces, args, parsePieceStyle)
	case "hint":
		return s.hint()
	case "undo":
		return s.undo()
	case "save":
		return s.save(fileArgument(input))
	case "load":
		return s.load(fileArgument(input))
	case "resign":
		return s.resign()
	case "new":
		return s.newGame(args)
	default:
		return s.playMove(input)
	}
}

func (s *session) playStockfishTurn() error {
	legal, err := s.stockfish.LegalMoves(s.game.FEN)
	if err != nil {
		return err
	}
	best, err := s.stockfish.BestMove(s.game.History, s.config.Depth, s.config.Skill)
	if err != nil {
		return err
	}
	san := sanBase(s.game.FEN, best, legal)
	if err := s.game.play(s.stockfish, best, san); err != nil {
		return err
	}
	s.notice, err = s.game.updateResult(s.stockfish)
	if s.game.Result == "*" {
		s.notice = "Stockfish played " + s.game.History[len(s.game.History)-1].SAN
	}
	return err
}

func (s *session) playMove(input string) string {
	if s.game.Result != "*" {
		return gameOverNotice
	}
	legal, err := s.stockfish.LegalMoves(s.game.FEN)
	if err != nil {
		return stockfishError(err)
	}
	uci, san, err := resolveMove(s.game.FEN, input, legal)
	if err != nil {
		return err.Error()
	}
	if err := s.game.play(s.stockfish, uci, san); err != nil {
		return stockfishError(err)
	}
	notice, err := s.game.updateResult(s.stockfish)
	if err != nil {
		return stockfishError(err)
	}
	return notice
}

func (s *session) hint() string {
	if s.game.Result != "*" {
		return gameOverNotice
	}
	legal, err := s.stockfish.LegalMoves(s.game.FEN)
	if err != nil {
		return stockfishError(err)
	}
	best, err := s.stockfish.BestMove(s.game.History, s.config.Depth, MaxSkill)
	if err != nil {
		return stockfishError(err)
	}
	return "Suggested move: " + sanBase(s.game.FEN, best, legal)
}

func (s *session) undo() string {
	if s.game.Result != "*" {
		// If the rules did not end the game, it was resigned (or agreed, in a
		// loaded PGN), so resume it without taking back a turn.
		if _, err := s.game.updateResult(s.stockfish); err != nil {
			return stockfishError(err)
		}
		if s.game.Result == "*" {
			return "Game resumed."
		}
	}
	if !s.game.undo() {
		return "Nothing to undo."
	}
	return "Undid the last turn."
}

func (s *session) save(path string) string {
	if path != s.savedFile {
		if _, err := os.Stat(path); err == nil && !s.confirm("Overwrite "+path+"?") {
			return "Not saved."
		}
	}
	if err := savePGN(path, s.game); err != nil {
		return "Save failed: " + err.Error()
	}
	s.savedFile = path
	return "Saved " + path
}

func (s *session) load(path string) string {
	game, err := loadPGN(s.stockfish, path, s.game.PlayerColor)
	if err != nil {
		return "Load failed: " + err.Error()
	}
	s.game, s.savedFile = game, ""
	return fmt.Sprintf("Loaded %s (%d half-moves).", path, len(game.History))
}

func (s *session) resign() string {
	if s.game.Result != "*" {
		return ""
	}
	s.game.Result = "0-1"
	if s.game.PlayerColor == "b" {
		s.game.Result = "1-0"
	}
	return "You resigned."
}

func (s *session) newGame(args []string) string {
	color := s.game.PlayerColor
	if len(args) > 1 {
		return "Usage: new [white|black]"
	}
	if len(args) == 1 {
		switch strings.ToLower(args[0]) {
		case "white", "w":
			color = "w"
		case "black", "b":
			color = "b"
		default:
			return "Choose white or black: new white / new black"
		}
	}
	s.game, s.savedFile = newGame(color), ""
	if err := s.stockfish.NewGame(); err != nil {
		return stockfishError(err)
	}
	return "New game. You are " + colorName(color) + "."
}

// saveRecovery keeps an unfinished game when Stockfish has failed.
func (s *session) saveRecovery() {
	if len(s.game.History) == 0 {
		return
	}
	path := time.Now().Format("recovered-20060102-150405.pgn")
	if err := savePGN(path, s.game); err != nil {
		fmt.Fprintln(os.Stderr, "Could not save the game:", err)
		return
	}
	fmt.Fprintf(os.Stderr, "Game saved; resume it with: load %s\n", path)
}

func (s *session) pause() {
	fmt.Print("\nPress Enter to continue...")
	s.input.Scan()
}

func (s *session) confirm(question string) bool {
	fmt.Print("\n" + question + " [y/N] ")
	s.input.Scan()
	answer := strings.ToLower(strings.TrimSpace(s.input.Text()))
	return answer == "y" || answer == "yes"
}

func stockfishError(err error) string {
	return "Stockfish error: " + err.Error()
}

// fileArgument returns everything after the command word, so paths may contain
// spaces, or the default PGN file if nothing was given.
func fileArgument(input string) string {
	path := strings.TrimSpace(strings.TrimPrefix(input, strings.Fields(input)[0]))
	if path == "" {
		return DefaultPGNFile
	}
	return path
}

// updateSetting shows the current value if no argument was given; otherwise it
// parses the argument and stores it.
func updateSetting[T any](name string, value *T, args []string, parse func(string) (T, error)) string {
	if len(args) == 0 {
		return fmt.Sprintf("%s: %v.", name, *value)
	}
	parsed, err := parse(strings.Join(args, " "))
	if err != nil {
		return err.Error()
	}
	*value = parsed
	return fmt.Sprintf("%s set to %v.", name, parsed)
}

func parseDepth(value string) (int, error) {
	depth, err := strconv.Atoi(value)
	if err != nil || depth < 1 {
		return 0, errors.New("Depth must be a positive integer.")
	}
	return depth, nil
}

func parseSkill(value string) (int, error) {
	skill, err := strconv.Atoi(value)
	if err != nil || skill < 0 || skill > MaxSkill {
		return 0, fmt.Errorf("Skill must be between 0 and %d.", MaxSkill)
	}
	return skill, nil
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
