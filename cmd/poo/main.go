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

	moves := 0 // total moves over all levels
	for i, start := range levels {
		cleared, err := play(t, start.Clone(), &moves)
		if err != nil || !cleared {
			return err
		}
		if i < len(levels)-1 {
			if quit, err := pause(t, "\nlevel clear, press any key\n"); quit || err != nil {
				return err
			}
		}
	}
	_, err = pause(t, fmt.Sprintf("\nall levels clear in %d moves\npress any key to quit\n", moves))
	return err
}

// play runs one level until the player clears it or quits. It returns
// cleared=false when the player quits. It adds each move to *moves.
func play(t *tui.Terminal, cur *level.Level, moves *int) (cleared bool, err error) {
	for {
		t.Clear()
		t.Print(cur.Render())
		if game.Solved(cur) {
			return true, nil
		}
		t.Print("\npress q to quit\n")
		k, err := t.ReadKey()
		if err != nil {
			return false, err
		}
		if k == 'q' || k == tui.KeyCtrlC {
			return false, nil
		}
		if d, ok := keyDirs[k]; ok {
			var r game.Result
			cur, r = game.Move(cur, d)
			if r.Moved {
				*moves++
			}
		}
	}
}

// pause prints msg and waits for a key. Ctrl-C returns quit=true.
func pause(t *tui.Terminal, msg string) (quit bool, err error) {
	t.Print(msg)
	k, err := t.ReadKey()
	return k == tui.KeyCtrlC, err
}

// keyDirs maps WASD (either case) and the arrow keys to directions.
var keyDirs = map[tui.Key]game.Dir{
	'w': game.Up, 'W': game.Up, tui.KeyUp: game.Up,
	's': game.Down, 'S': game.Down, tui.KeyDown: game.Down,
	'a': game.Left, 'A': game.Left, tui.KeyLeft: game.Left,
	'd': game.Right, 'D': game.Right, tui.KeyRight: game.Right,
}
