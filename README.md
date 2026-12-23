# chess-cli

A small terminal chess client for playing against [Stockfish](https://stockfishchess.org/).

## Demo

![demo](/demo.svg)

## Requirements

Go 1.19+ and Stockfish on `PATH`.

## Install

```bash
go install github.com/scottmangiapane/chess-cli@latest
chess-cli
```

If the command isn't found, add Go's bin directory (`$(go env GOPATH)/bin`) to your `PATH`. To build from a clone instead, run `go build -o chess-cli .` and start it with `./chess-cli`.

You play White by default. Use `new black` to play Black. Run `chess-cli -h` for startup options.

| Flag | Default | Description |
|---|---:|---|
| `-depth N` | `8` | Search depth (each move is capped at 30 seconds) |
| `-skill N` | `20` | Stockfish skill level, `0` (weakest) to `20` |
| `-theme NAME` | `classic` | `classic`, `midnight`, or `forest` |
| `-pieces STYLE` | `unicode` | `unicode` or `letters` |
| `-no-color` | off | Disable terminal colors |
| `-stockfish PATH` | `stockfish` | Stockfish executable |
| `-threads N` | CPU count | Stockfish threads |
| `-hash-mb N` | `256` | Stockfish hash size in MB |

Example: `chess-cli -depth 12 -theme midnight -pieces letters`.

### Config file

To change the defaults, create `~/.config/chess-cli/config` (or `$XDG_CONFIG_HOME/chess-cli/config`). It takes the same options as the command line, one per line:

```
# Lines starting with # are comments
depth = 12
theme = midnight
pieces = letters
no-color = true
```

Command-line flags override the file, e.g. `-no-color=false`.

## Test

```bash
go test ./...
```

Tests that need Stockfish are skipped if it isn't on `PATH`.

## Play

Enter moves in chess notation (`e4`, `Nf3`, `O-O`) or coordinate notation (`e2e4`). Commands: `hint`, `undo`, `resign`, `new [white|black]`, `save [FILE]`, `load [FILE]`, `depth [N]`, `skill [0-20]`, `theme [NAME]`, `pieces [unicode|letters]`, `fen`, `help`, and `quit`. `save` and `load` use `game.pgn` in the current directory unless you give a file name. `undo` after resigning resumes the game.

Use the arrow keys to edit a line before entering it, or to recall earlier ones.

For an easier opponent, lower the skill level: `skill 0` is the weakest. Hints always use full strength.

Games are drawn automatically by stalemate, threefold repetition, the fifty-move rule, or insufficient material.

The last move is highlighted on the board, which supports multiple themes. Pieces can be shown as Unicode chess glyphs or letters.
