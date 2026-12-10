package game

import "github.com/chazu/poo/internal/level"

// Session is one play of a level. It keeps the moves made so far, so the
// player can undo them or restart.
type Session struct {
	start   *level.Level
	Cur     *level.Level
	Moves   int // moves made and not undone
	Pushes  int // pushes made and not undone
	history []step
}

// step is one move: the state before it and what the move did.
type step struct {
	before *level.Level
	result Result
}

// NewSession starts a session on l. It does not change l.
func NewSession(l *level.Level) *Session {
	return &Session{start: l, Cur: l}
}

// Move tries one move. A blocked move changes nothing and is not recorded.
func (s *Session) Move(d Dir) Result {
	next, r := Move(s.Cur, d)
	if !r.Moved {
		return r
	}
	s.history = append(s.history, step{before: s.Cur, result: r})
	s.Cur = next
	s.Moves++
	if r.Pushed {
		s.Pushes++
	}
	return r
}

// Undo takes back the last move, push included. It reports false when
// there is nothing to undo.
func (s *Session) Undo() bool {
	if len(s.history) == 0 {
		return false
	}
	last := s.history[len(s.history)-1]
	s.history = s.history[:len(s.history)-1]
	s.Cur = last.before
	s.Moves--
	if last.result.Pushed {
		s.Pushes--
	}
	return true
}

// Restart puts the level back to its start and clears the history.
func (s *Session) Restart() {
	*s = *NewSession(s.start)
}
