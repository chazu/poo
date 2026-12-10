// Package tui puts the terminal in raw mode and reads single keys.
package tui

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Key is one key press. A printable key is its byte value. Other keys use
// the constants below, which are outside the byte range.
type Key int

// Keys that are not printable characters.
const (
	KeyCtrlC Key = 3
	KeyUp    Key = 256 + iota
	KeyDown
	KeyRight
	KeyLeft
)

// Terminal is a raw-mode terminal on stdin and stdout.
type Terminal struct {
	fd    int
	state *term.State
	out   io.Writer
	buf   []byte // bytes read from stdin but not yet returned as keys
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

// ReadKey blocks until a key is available and returns it. It decodes the
// arrow key sequences ESC [ A to ESC [ D.
func (t *Terminal) ReadKey() (Key, error) {
	for len(t.buf) == 0 {
		var b [64]byte
		n, err := os.Stdin.Read(b[:])
		if err != nil {
			return 0, err
		}
		t.buf = append(t.buf, b[:n]...)
	}
	if len(t.buf) >= 3 && t.buf[0] == 0x1b && t.buf[1] == '[' {
		if k, ok := arrows[t.buf[2]]; ok {
			t.buf = t.buf[3:]
			return k, nil
		}
	}
	k := Key(t.buf[0])
	t.buf = t.buf[1:]
	return k, nil
}

var arrows = map[byte]Key{'A': KeyUp, 'B': KeyDown, 'C': KeyRight, 'D': KeyLeft}
