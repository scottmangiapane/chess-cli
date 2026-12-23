package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

const DefaultPGNFile = "game.pgn"

var pgnTagPattern = regexp.MustCompile(`^\[([A-Za-z0-9_]+)\s+"((?:\\.|[^"\\])*)"\]$`)

func savePGN(path string, game Game) error {
	white, black := "Player", "Stockfish"
	if game.PlayerColor == "b" {
		white, black = black, white
	}

	var out strings.Builder
	fmt.Fprintln(&out, `[Event "Chess CLI"]`)
	fmt.Fprintln(&out, `[Site "Local"]`)
	fmt.Fprintf(&out, "[Date \"%s\"]\n", time.Now().Format("2006.01.02"))
	fmt.Fprintln(&out, `[Round "1"]`)
	fmt.Fprintf(&out, "[White \"%s\"]\n", white)
	fmt.Fprintf(&out, "[Black \"%s\"]\n", black)
	fmt.Fprintf(&out, "[Result \"%s\"]\n\n", game.Result)

	for i, move := range game.History {
		if i%2 == 0 {
			fmt.Fprintf(&out, "%d. ", i/2+1)
		}
		out.WriteString(move.SAN + " ")
	}
	out.WriteString(game.Result + "\n")

	return os.WriteFile(path, []byte(out.String()), 0644)
}

// loadPGN replays the first game in a PGN file. The player's color comes from
// the tags savePGN writes, or defaultColor if they are missing.
func loadPGN(stockfish *Stockfish, path, defaultColor string) (Game, error) {
	game := newGame(defaultColor)
	movetext, err := readPGN(path, &game)
	if err != nil {
		return Game{}, err
	}
	tokens, err := tokenizePGNMovetext(movetext)
	if err != nil {
		return Game{}, fmt.Errorf("parse %s: %w", path, err)
	}

	for _, token := range tokens {
		if isPGNResult(token) {
			game.Result = token
			break
		}
		if err := playPGNMove(stockfish, &game, token); err != nil {
			return Game{}, fmt.Errorf("PGN move %q at ply %d: %w", token, len(game.History)+1, err)
		}
	}

	if game.Result == "*" {
		if _, err := game.updateResult(stockfish); err != nil {
			return Game{}, fmt.Errorf("check loaded game status: %w", err)
		}
	}
	if !isPGNResult(game.Result) {
		return Game{}, fmt.Errorf("invalid PGN result %q", game.Result)
	}
	return game, nil
}

// readPGN applies the first game's tags to game and returns its movetext.
func readPGN(path string, game *Game) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var movetext strings.Builder
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 1024*1024)
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), "\uFEFF")
		tag := pgnTagPattern.FindStringSubmatch(line)
		if tag == nil {
			movetext.WriteString(line + "\n")
			continue
		}
		if strings.TrimSpace(movetext.String()) != "" {
			break // A second game starts here.
		}
		if err := applyPGNTag(game, strings.ToLower(tag[1]), tag[2]); err != nil {
			return "", err
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return movetext.String(), nil
}

func applyPGNTag(game *Game, key, value string) error {
	switch {
	case key == "white" && strings.EqualFold(value, "Player"):
		game.PlayerColor = "w"
	case key == "black" && strings.EqualFold(value, "Player"):
		game.PlayerColor = "b"
	case key == "result" && value != "":
		game.Result = value
	case key == "fen", key == "setup" && value == "1":
		return errors.New("custom starting positions are not supported")
	}
	return nil
}

func playPGNMove(stockfish *Stockfish, game *Game, token string) error {
	legal, err := stockfish.LegalMoves(game.FEN)
	if err != nil {
		return err
	}
	uci, san, err := resolveMove(game.FEN, token, legal)
	if err != nil {
		return err
	}
	return game.play(stockfish, uci, san)
}

func isPGNResult(token string) bool {
	switch token {
	case "1-0", "0-1", "1/2-1/2", "*":
		return true
	default:
		return false
	}
}

// tokenizePGNMovetext removes comments, variations, and annotations, then separates move
// numbers from SAN even when they are attached (for example, "1.e4").
func tokenizePGNMovetext(input string) ([]string, error) {
	var clean strings.Builder
	braceDepth, variationDepth := 0, 0
	inLineComment := false

	for _, r := range input {
		switch {
		case inLineComment:
			if r == '\n' {
				inLineComment = false
				clean.WriteByte(' ')
			}
		case braceDepth > 0:
			if r == '{' {
				braceDepth++
			} else if r == '}' {
				braceDepth--
				if braceDepth == 0 {
					clean.WriteByte(' ')
				}
			}
		case variationDepth > 0:
			if r == '(' {
				variationDepth++
			} else if r == ')' {
				variationDepth--
				if variationDepth == 0 {
					clean.WriteByte(' ')
				}
			}
		case r == ';':
			inLineComment = true
		case r == '{':
			braceDepth = 1
			clean.WriteByte(' ')
		case r == '(':
			variationDepth = 1
			clean.WriteByte(' ')
		case r == ')':
			return nil, fmt.Errorf("unexpected closing variation parenthesis")
		default:
			clean.WriteRune(r)
		}
	}
	if braceDepth != 0 {
		return nil, fmt.Errorf("unterminated brace comment")
	}
	if variationDepth != 0 {
		return nil, fmt.Errorf("unterminated variation")
	}

	var tokens []string
	for _, raw := range strings.Fields(clean.String()) {
		token := stripPGNMoveNumber(raw)
		isAnnotation := strings.Trim(token, "!?") == "" || strings.HasPrefix(token, "$")
		if !isAnnotation && !strings.EqualFold(token, "e.p.") {
			tokens = append(tokens, token)
		}
	}
	return tokens, nil
}

func stripPGNMoveNumber(token string) string {
	i := 0
	for i < len(token) && token[i] >= '0' && token[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(token) || token[i] != '.' {
		return token
	}
	for i < len(token) && token[i] == '.' {
		i++
	}
	return token[i:]
}
