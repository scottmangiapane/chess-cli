# chess-cli

A small terminal chess client for playing against [Stockfish](https://stockfishchess.org/).

## Demo

![demo](/demo.svg)

## Requirements

Go 1.19+ and Stockfish on `PATH`.

## Build and run

```bash
go build -o chess-cli .
./chess-cli
```

You play White by default. Use `new black` to play Black. Run `./chess-cli -h` for startup options. Options are configured with command-line flags only; use a shell alias for preferred defaults.

| Flag | Default | Description |
|---|---:|---|
| `-stockfish PATH` | `stockfish` | Stockfish executable |
| `-depth N` | `8` | Search depth (each move is capped at 30 seconds) |
| `-skill N` | `20` | Stockfish skill level, `0` (weakest) to `20` |
| `-threads N` | CPU count | Stockfish threads |
| `-hash-mb N` | `256` | Stockfish hash size in MB |
| `-no-color` | off | Disable terminal colors |
| `-theme NAME` | `classic` | `classic`, `midnight`, or `forest` |
| `-pieces STYLE` | `unicode` | `unicode` or `letters` |

Example: `./chess-cli -theme midnight -pieces letters -depth 12`.

## Test

```bash
go test ./...
```

Tests that need Stockfish are skipped if it isn't on `PATH`.

## Play

Enter moves in chess notation (`e4`, `Nf3`, `O-O`) or coordinate notation (`e2e4`). Commands: `help`, `fen`, `hint`, `depth [N]`, `skill [0-20]`, `theme [NAME]`, `pieces [unicode|letters]`, `undo`, `save [FILE]`, `load [FILE]`, `resign`, `new [white|black]`, and `quit`. `save` and `load` use `game.pgn` in the current directory unless you give a file name. `undo` after resigning resumes the game.

For an easier opponent, lower the skill level: `skill 0` is the weakest. Hints always use full strength.

Games are drawn automatically by stalemate, threefold repetition, the fifty-move rule, or insufficient material.

The board supports multiple themes. Pieces can be shown as Unicode chess glyphs or letters.
