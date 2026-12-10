// Command poo is a small ASCII puzzle game. You are a dung beetle that
// pushes dung balls into burrows.
package main

import (
	"fmt"
	"os"

	"github.com/chazu/poo/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "poo:", err)
		os.Exit(1)
	}
}

func run() (err error) {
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

	t.Print("poo\n\npress q to quit\n")
	for {
		k, err := t.ReadKey()
		if err != nil {
			return err
		}
		if k == 'q' || k == tui.KeyCtrlC {
			return nil
		}
	}
}
