// Command poo is a small ASCII puzzle game. You are a dung beetle that
// pushes dung balls into burrows.
package main

import (
	"fmt"
	"os"

	"github.com/chazu/poo/internal/game"
	"github.com/chazu/poo/internal/level"
	"github.com/chazu/poo/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "poo:", err)
		os.Exit(1)
	}
}

func run() (err error) {
	levels, err := level.All()
	if err != nil {
		return err
	}
	cur := levels[0].Clone()

	t, err := tui.Open()
	if err != nil {
		return err
	}
	// Restore the terminal on every exit path, also on panic.
	defer func() {
		r := recover()
		t.Close()
		if r != nil {
			panic(r)
		}
	}()

	for {
		t.Clear()
		t.Print(cur.Render())
		t.Print("\npress q to quit\n")
		k, err := t.ReadKey()
		if err != nil {
			return err
		}
		if k == 'q' || k == tui.KeyCtrlC {
			return nil
		}
		if d, ok := keyDirs[k]; ok {
			cur, _ = game.Move(cur, d)
		}
	}
}

// keyDirs maps WASD (either case) and the arrow keys to directions.
var keyDirs = map[tui.Key]game.Dir{
	'w': game.Up, 'W': game.Up, tui.KeyUp: game.Up,
	's': game.Down, 'S': game.Down, tui.KeyDown: game.Down,
	'a': game.Left, 'A': game.Left, tui.KeyLeft: game.Left,
	'd': game.Right, 'D': game.Right, tui.KeyRight: game.Right,
}
