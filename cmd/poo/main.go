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
		cleared, err := play(t, start, i+1, len(levels), &moves)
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

// play runs level num of total until the player clears it or quits. It returns
// cleared=false when the player quits. On a clear it adds the level's
// move count (undone moves not counted) to *moves.
func play(t *tui.Terminal, start *level.Level, num, total int, moves *int) (cleared bool, err error) {
	s := game.NewSession(start)
	for {
		t.Clear()
		t.Print(s.Cur.Render())
		t.Print(hud(s, num, total))
		if game.Solved(s.Cur) {
			*moves += s.Moves
			return true, nil
		}
		k, err := t.ReadKey()
		if err != nil {
			return false, err
		}
		switch k {
		case 'q', tui.KeyCtrlC:
			return false, nil
		case 'u', 'U':
			s.Undo()
		case 'r', 'R':
			s.Restart()
		default:
			if d, ok := keyDirs[k]; ok {
				s.Move(d)
			}
		}
	}
}

// hud returns the status line and the controls line drawn below the grid.
func hud(s *game.Session, num, total int) string {
	return fmt.Sprintf("\nlevel %d/%d  moves %d  pushes %d\n%s\n",
		num, total, s.Moves, s.Pushes, controls)
}

const controls = "WASD/arrows move  u undo  r restart  q quit"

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
