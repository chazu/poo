// Package tui puts the terminal in raw mode and reads single keys.
package tui

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Key values that are not printable characters.
const (
	KeyCtrlC = 3
)

// Terminal is a raw-mode terminal on stdin and stdout.
type Terminal struct {
	fd    int
	state *term.State
	out   io.Writer
}

// Open puts stdin in raw mode, hides the cursor, and clears the screen.
// The caller must call Close to restore the terminal.
func Open() (*Terminal, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("stdin is not a terminal")
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("make raw: %w", err)
	}
	t := &Terminal{fd: fd, state: state, out: os.Stdout}
	fmt.Fprint(t.out, "\x1b[?25l") // hide cursor
	t.Clear()
	return t, nil
}

// Close shows the cursor, clears the screen, and restores the terminal mode.
// It is safe to call more than once.
func (t *Terminal) Close() {
	if t.state == nil {
		return
	}
	fmt.Fprint(t.out, "\x1b[2J\x1b[H\x1b[?25h")
	term.Restore(t.fd, t.state)
	t.state = nil
}

// Clear clears the screen and moves the cursor to the top left.
func (t *Terminal) Clear() {
	fmt.Fprint(t.out, "\x1b[2J\x1b[H")
}

// Print writes text at the cursor. In raw mode "\n" does not return the
// carriage, so Print changes each "\n" to "\r\n".
func (t *Terminal) Print(s string) {
	b := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			b = append(b, '\r')
		}
		b = append(b, s[i])
	}
	t.out.Write(b)
}

// ReadKey blocks until it reads one byte from stdin.
func (t *Terminal) ReadKey() (byte, error) {
	var buf [1]byte
	if _, err := os.Stdin.Read(buf[:]); err != nil {
		return 0, err
	}
	return buf[0], nil
}
