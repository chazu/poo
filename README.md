# poo

poo is a small ASCII puzzle game for the terminal. You are a dung beetle. Push each dung ball into a burrow to clear the level.

## Build and run

You need Go 1.26 or later (see `go.mod`).

```sh
go run ./cmd/poo
```

To build a binary, run `go build ./cmd/poo`.

## Controls

| Key | Action |
| --- | --- |
| W A S D or arrow keys | Move the beetle |
| u | Undo the last move |
| r | Restart the level |
| q or Ctrl-C | Quit |

## Rules

- The beetle moves one cell at a time. Walls stop it.
- If a ball is in the next cell, the beetle pushes it one cell. The push fails if a wall or a second ball is behind the ball.
- The beetle cannot pull a ball.
- A level is clear when every ball is on a burrow.

## Level files

The game includes the levels in `internal/level/levels/`. It plays them in file-name order (`01.txt`, `02.txt`, and so on). To add a level, add a new file there and rebuild.

Each line of a level file is one row of the grid:

| Character | Meaning |
| --- | --- |
| `#` | Wall |
| space or `.` | Floor |
| `b` | Beetle |
| `o` | Dung ball |
| `O` | Empty burrow |
| `@` | Ball on a burrow |
| `+` | Beetle on a burrow |

Rows can have different lengths. A level must have exactly one beetle, and it must not have more balls than burrows.
